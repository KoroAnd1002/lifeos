//go:build windows

// Real-time phone sync: the laptop is the hub on the home Wi-Fi.
// The phone installs LIFEOS as a PWA from the laptop's address,
// pairs once with a 6-digit code, then both sides push changes
// live over Server-Sent Events. No cloud, no account.
package main

import (
	"crypto/rand"
	_ "embed"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"math/big"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"time"
)

//go:embed assets/lifeos-192.png
var icon192 []byte

//go:embed assets/lifeos-512.png
var icon512 []byte

type syncConfig struct {
	PairCode string            `json:"pairCode"`
	Tokens   map[string]string `json:"tokens"` // token -> device name
}

var (
	syncCfg     syncConfig
	syncCfgPath string
	stateVer    atomic.Int64
	clientsMu   sync.Mutex
	clients     = map[chan string]bool{}
	pairMu      sync.Mutex
	pairFails   = map[string]int{}
)

func loadSyncConfig() {
	syncCfgPath = filepath.Join(filepath.Dir(dataPath), "lifeos-sync.json")
	if b, err := os.ReadFile(syncCfgPath); err == nil {
		json.Unmarshal(b, &syncCfg)
	}
	if syncCfg.Tokens == nil {
		syncCfg.Tokens = map[string]string{}
	}
	if len(syncCfg.PairCode) != 6 {
		n, _ := rand.Int(rand.Reader, big.NewInt(900000))
		syncCfg.PairCode = fmt.Sprintf("%06d", n.Int64()+100000)
		saveSyncConfig()
	}
}
func saveSyncConfig() {
	b, _ := json.MarshalIndent(syncCfg, "", "  ")
	os.WriteFile(syncCfgPath, b, 0o600)
}
func isLoopback(r *http.Request) bool {
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		host = r.RemoteAddr
	}
	ip := net.ParseIP(host)
	return ip != nil && ip.IsLoopback()
}
func authed(r *http.Request) bool {
	if isLoopback(r) {
		return true
	}
	token := r.Header.Get("X-Lifeos-Token")
	if token == "" {
		token = r.URL.Query().Get("token")
	}
	_, ok := syncCfg.Tokens[token]
	return ok && token != ""
}
func originOK(w http.ResponseWriter, r *http.Request) bool {
	if origin := r.Header.Get("Origin"); origin != "" && origin != "http://"+r.Host {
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
func broadcast(origin string) {
	msg := fmt.Sprintf(`{"version":%d,"origin":%q}`, stateVer.Load(), origin)
	clientsMu.Lock()
	defer clientsMu.Unlock()
	for ch := range clients {
		select {
		case ch <- msg:
		default: // slow client: it will resync on reconnect
		}
	}
}
func lanAddresses(port string) []string {
	var out []string
	ifaces, _ := net.Interfaces()
	for _, iface := range ifaces {
		if iface.Flags&net.FlagUp == 0 || iface.Flags&net.FlagLoopback != 0 {
			continue
		}
		addrs, _ := iface.Addrs()
		for _, a := range addrs {
			if ipnet, ok := a.(*net.IPNet); ok {
				if ip4 := ipnet.IP.To4(); ip4 != nil && ip4.IsPrivate() {
					out = append(out, "http://"+ip4.String()+":"+port+"/")
				}
			}
		}
	}
	return out
}

func registerSyncRoutes(mux *http.ServeMux, port *string) {
	mux.HandleFunc("/manifest.webmanifest", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/manifest+json")
		fmt.Fprint(w, `{"name":"LIFEOS by Koroand","short_name":"LIFEOS","start_url":"/",`+
			`"display":"standalone","background_color":"#0b132b","theme_color":"#1d3557",`+
			`"icons":[{"src":"/icon-192.png","sizes":"192x192","type":"image/png"},`+
			`{"src":"/icon-512.png","sizes":"512x512","type":"image/png","purpose":"any maskable"}]}`)
	})
	mux.HandleFunc("/icon-192.png", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "image/png")
		w.Write(icon192)
	})
	mux.HandleFunc("/icon-512.png", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "image/png")
		w.Write(icon512)
	})
	mux.HandleFunc("/sw.js", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/javascript")
		fmt.Fprint(w, `self.addEventListener('install',e=>{e.waitUntil(caches.open('lifeos-v1').then(c=>c.addAll(['/','/manifest.webmanifest','/icon-192.png','/icon-512.png'])));self.skipWaiting()});
self.addEventListener('activate',e=>e.waitUntil(clients.claim()));
self.addEventListener('fetch',e=>{const u=new URL(e.request.url);
if(u.pathname.startsWith('/api/'))return; // data always live from the laptop
e.respondWith(fetch(e.request).then(r=>{const c=r.clone();caches.open('lifeos-v1').then(k=>k.put(e.request,c));return r}).catch(()=>caches.match(e.request)))});
`)
	})
	mux.HandleFunc("/api/pair", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || !originOK(w, r) {
			return
		}
		var body struct {
			Code string `json:"code"`
			Name string `json:"name"`
		}
		if json.NewDecoder(r.Body).Decode(&body) != nil {
			http.Error(w, "bad request", http.StatusBadRequest)
			return
		}
		ip, _, _ := net.SplitHostPort(r.RemoteAddr)
		pairMu.Lock()
		if pairFails[ip] >= 10 {
			pairMu.Unlock()
			http.Error(w, "too many attempts, restart LIFEOS on the laptop", http.StatusTooManyRequests)
			return
		}
		if body.Code != syncCfg.PairCode {
			pairFails[ip]++
			pairMu.Unlock()
			http.Error(w, "wrong code", http.StatusUnauthorized)
			return
		}
		delete(pairFails, ip)
		pairMu.Unlock()
		raw := make([]byte, 24)
		rand.Read(raw)
		token := hex.EncodeToString(raw)
		name := body.Name
		if name == "" {
			name = "Phone"
		}
		syncCfg.Tokens[token] = name
		saveSyncConfig()
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]any{"token": token, "version": stateVer.Load()})
	})
	mux.HandleFunc("/api/info", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		if isLoopback(r) {
			devices := []string{}
			for _, name := range syncCfg.Tokens {
				devices = append(devices, name)
			}
			json.NewEncoder(w).Encode(map[string]any{
				"pairCode": syncCfg.PairCode, "addresses": lanAddresses(*port),
				"devices": devices, "version": stateVer.Load()})
			return
		}
		if !authed(r) {
			http.Error(w, "pair first", http.StatusUnauthorized)
			return
		}
		json.NewEncoder(w).Encode(map[string]any{"paired": true, "version": stateVer.Load()})
	})
	mux.HandleFunc("/api/events", func(w http.ResponseWriter, r *http.Request) {
		if !authed(r) {
			http.Error(w, "pair first", http.StatusUnauthorized)
			return
		}
		flusher, ok := w.(http.Flusher)
		if !ok {
			http.Error(w, "no streaming", http.StatusInternalServerError)
			return
		}
		w.Header().Set("Content-Type", "text/event-stream")
		w.Header().Set("Cache-Control", "no-store")
		ch := make(chan string, 8)
		clientsMu.Lock()
		clients[ch] = true
		clientsMu.Unlock()
		defer func() {
			clientsMu.Lock()
			delete(clients, ch)
			clientsMu.Unlock()
		}()
		fmt.Fprintf(w, "data: {\"version\":%d,\"origin\":\"hello\"}\n\n", stateVer.Load())
		flusher.Flush()
		heartbeat := time.NewTicker(25 * time.Second)
		defer heartbeat.Stop()
		for {
			select {
			case msg := <-ch:
				fmt.Fprintf(w, "data: %s\n\n", msg)
				flusher.Flush()
			case <-heartbeat.C:
				fmt.Fprint(w, ": ping\n\n")
				flusher.Flush()
			case <-r.Context().Done():
				return
			}
		}
	})
}
