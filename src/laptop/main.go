//go:build windows

// LIFEOS desktop app.
//
// A single .exe that:
//   - serves the embedded LIFEOS web app on 127.0.0.1 (fixed port),
//   - stores your data in lifeos-data.json next to the exe
//     (falling back to %APPDATA%\LIFEOS if that folder is read-only),
//   - opens LIFEOS as its own app window (Edge/Chrome app mode,
//     no browser tabs or address bar, no console window),
//   - exits when you close the app window,
//   - is single-instance: launching it again just opens a window
//     to the already-running app.
package main

import (
	_ "embed"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

//go:embed index.html
var indexHTML []byte

var (
	dataMu   sync.Mutex
	dataPath string
)

func resolveDataPath() string {
	if exe, err := os.Executable(); err == nil {
		p := filepath.Join(filepath.Dir(exe), "lifeos-data.json")
		// Probe writability without clobbering existing data.
		if f, err := os.OpenFile(p, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o644); err == nil {
			f.Close()
			if st, err := os.Stat(p); err == nil && st.Size() == 0 {
				os.Remove(p) // was just our probe; "no data yet" state
			}
			return p
		}
	}
	if appData := os.Getenv("APPDATA"); appData != "" {
		dir := filepath.Join(appData, "LIFEOS")
		os.MkdirAll(dir, 0o755)
		return filepath.Join(dir, "lifeos-data.json")
	}
	return "lifeos-data.json"
}

// sameOrigin guards the data/shutdown endpoints: only LIFEOS's own
// page (served from 127.0.0.1) may use them. A website the user visits
// must not be able to POST to the local app and overwrite his data
// or shut it down. Requiring a JSON content type also forces a CORS
// preflight for cross-origin callers, which this server never grants.
func sameOrigin(w http.ResponseWriter, r *http.Request) bool {
	host := r.Host
	if !strings.HasPrefix(host, "127.0.0.1:") && !strings.HasPrefix(host, "localhost:") {
		http.Error(w, "forbidden", http.StatusForbidden)
		return false
	}
	if origin := r.Header.Get("Origin"); origin != "" && origin != "http://"+host {
		http.Error(w, "forbidden", http.StatusForbidden)
		return false
	}
	if r.Method == http.MethodPost &&
		!strings.HasPrefix(r.Header.Get("Content-Type"), "application/json") {
		http.Error(w, "expected json", http.StatusUnsupportedMediaType)
		return false
	}
	return true
}

func handleState(w http.ResponseWriter, r *http.Request) {
	if !originOK(w, r) {
		return
	}
	if !authed(r) {
		http.Error(w, "pair first", http.StatusUnauthorized)
		return
	}
	dataMu.Lock()
	defer dataMu.Unlock()
	switch r.Method {
	case http.MethodGet:
		b, err := os.ReadFile(dataPath)
		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("Cache-Control", "no-store")
		if err != nil || len(b) == 0 {
			if r.URL.Query().Get("v") == "2" {
				fmt.Fprintf(w, `{"version":%d,"state":null}`, stateVer.Load())
				return
			}
			w.WriteHeader(http.StatusNoContent) // first run: page uploads its data
			return
		}
		if r.URL.Query().Get("v") == "2" {
			fmt.Fprintf(w, `{"version":%d,"state":%s}`, stateVer.Load(), b)
			return
		}
		w.Write(b)
	case http.MethodPost:
		if base := r.Header.Get("X-Base-Version"); base != "" {
			var baseVer int64
			fmt.Sscan(base, &baseVer)
			if baseVer != stateVer.Load() {
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(http.StatusConflict)
				fmt.Fprintf(w, `{"version":%d}`, stateVer.Load())
				return
			}
		}
		body, err := io.ReadAll(io.LimitReader(r.Body, 20<<20))
		// Only accept a LIFEOS state object, so a stray request can
		// never replace the data file with junk.
		var probe struct {
			Tasks []json.RawMessage `json:"tasks"`
		}
		if err != nil || json.Unmarshal(body, &probe) != nil || probe.Tasks == nil {
			http.Error(w, "invalid data", http.StatusBadRequest)
			return
		}
		// Keep the previous good copy as lifeos-data.json.bak.
		if prev, err := os.ReadFile(dataPath); err == nil && len(prev) > 0 && json.Valid(prev) {
			os.WriteFile(dataPath+".bak", prev, 0o644)
		}
		tmp := dataPath + ".tmp"
		f, err := os.OpenFile(tmp, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, 0o644)
		if err != nil {
			http.Error(w, "write failed", http.StatusInternalServerError)
			return
		}
		if _, err := f.Write(body); err != nil {
			f.Close()
			http.Error(w, "write failed", http.StatusInternalServerError)
			return
		}
		f.Sync() // flush to disk before the rename, so a crash can't truncate data
		f.Close()
		if err := os.Rename(tmp, dataPath); err != nil {
			// Rename over an existing file can fail on some setups; fall back.
			if err := os.WriteFile(dataPath, body, 0o644); err != nil {
				http.Error(w, "write failed", http.StatusInternalServerError)
				return
			}
			os.Remove(tmp)
		}
		stateVer.Add(1)
		broadcast(r.Header.Get("X-Client-Id"))
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprintf(w, `{"version":%d}`, stateVer.Load())
	default:
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
	}
}

func findBrowser() string {
	candidates := []string{}
	for _, base := range []string{os.Getenv("ProgramFiles(x86)"), os.Getenv("ProgramFiles"), os.Getenv("LOCALAPPDATA")} {
		if base == "" {
			continue
		}
		candidates = append(candidates,
			filepath.Join(base, "Microsoft", "Edge", "Application", "msedge.exe"),
			filepath.Join(base, "Google", "Chrome", "Application", "chrome.exe"),
		)
	}
	for _, c := range candidates {
		if _, err := os.Stat(c); err == nil {
			return c
		}
	}
	return ""
}

// openAppWindow opens LIFEOS as a chromeless app window and blocks
// until that window closes. Returns false if no suitable browser
// was found (caller falls back to the default browser).
func openAppWindow(url string) bool {
	browser := findBrowser()
	if browser == "" {
		return false
	}
	profile := filepath.Join(os.Getenv("LOCALAPPDATA"), "LIFEOS", "browser-profile")
	os.MkdirAll(profile, 0o755)
	cmd := exec.Command(browser,
		"--app="+url,
		"--window-size=1280,880",
		"--user-data-dir="+profile,
		"--no-first-run",
		"--disable-features=Translate",
	)
	if err := cmd.Start(); err != nil {
		return false
	}
	cmd.Wait() // app window closed -> shut the app down
	return true
}

func isLifeosRunning(url string) bool {
	client := &http.Client{Timeout: 700 * time.Millisecond}
	resp, err := client.Get(url + "api/health")
	if err != nil {
		return false
	}
	defer resp.Body.Close()
	b, _ := io.ReadAll(io.LimitReader(resp.Body, 4096))
	return resp.StatusCode == http.StatusOK && len(b) > 0 &&
		string(b) == `{"app":"LIFEOS","ok":true}`
}

func main() {
	dataPath = resolveDataPath()
	loadSyncConfig()
	port := "8765"

	mux := http.NewServeMux()
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Header().Set("Cache-Control", "no-store")
		w.Write(indexHTML)
	})
	mux.HandleFunc("/api/state", handleState)
	registerSyncRoutes(mux, &port)
	mux.HandleFunc("/api/health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprint(w, `{"app":"LIFEOS","ok":true}`)
	})
	shutdown := make(chan struct{})
	var shutdownOnce sync.Once
	mux.HandleFunc("/api/shutdown", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || !isLoopback(r) || !originOK(w, r) {
			if r.Method != http.MethodPost {
				http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			}
			return
		}
		w.WriteHeader(http.StatusNoContent)
		shutdownOnce.Do(func() { close(shutdown) })
	})

	// Fixed port first so the app address (and browser storage) is stable.
	var ln net.Listener
	var err error
	for _, p := range []string{"8765", "8766", "8767"} {
		port = p
		ln, err = net.Listen("tcp", "0.0.0.0:"+port) // LAN: phone sync on home Wi-Fi
		if err == nil {
			break
		}
		// Port taken: if it's already LIFEOS, just open a window to it.
		url := "http://127.0.0.1:" + port + "/"
		if isLifeosRunning(url) {
			if !openAppWindow(url) {
				exec.Command("rundll32", "url.dll,FileProtocolHandler", url).Start()
			}
			return
		}
	}
	if err != nil {
		if exe, e := os.Executable(); e == nil {
			os.WriteFile(filepath.Join(filepath.Dir(exe), "lifeos-error.log"),
				[]byte("LIFEOS could not start: "+err.Error()), 0o644)
		}
		return
	}

	url := "http://127.0.0.1:" + port + "/"
	server := &http.Server{Handler: mux, ReadHeaderTimeout: 5 * time.Second}
	go server.Serve(ln)
	time.Sleep(250 * time.Millisecond)

	go func() {
		if !openAppWindow(url) {
			exec.Command("rundll32", "url.dll,FileProtocolHandler", url).Start()
		}
		// Window closed: keep the sync hub running in the background
		// so the phone stays connected. "Close LIFEOS app" in
		// Settings, or shutting down Windows, stops it.
	}()
	<-shutdown
	server.Close()
}
