//go:build windows

// LIFEOS Setup — install wizard by Koroand.
// Per-user install (no admin needed): app files, Desktop and
// Start Menu shortcuts, Windows uninstall entry, uninstaller.
package main

import (
	"embed"
	"fmt"
	"net/http"
	"time"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
	"unsafe"
)

//go:embed payload
var payload embed.FS

var (
	user32   = syscall.NewLazyDLL("user32.dll")
	kernel32 = syscall.NewLazyDLL("kernel32.dll")
	gdi32    = syscall.NewLazyDLL("gdi32.dll")
	comctl32 = syscall.NewLazyDLL("comctl32.dll")

	pRegisterClassExW   = user32.NewProc("RegisterClassExW")
	pCreateWindowExW    = user32.NewProc("CreateWindowExW")
	pDefWindowProcW     = user32.NewProc("DefWindowProcW")
	pShowWindow         = user32.NewProc("ShowWindow")
	pUpdateWindow       = user32.NewProc("UpdateWindow")
	pGetMessageW        = user32.NewProc("GetMessageW")
	pTranslateMessage   = user32.NewProc("TranslateMessage")
	pDispatchMessageW   = user32.NewProc("DispatchMessageW")
	pPostQuitMessage    = user32.NewProc("PostQuitMessage")
	pDestroyWindow      = user32.NewProc("DestroyWindow")
	pSendMessageW       = user32.NewProc("SendMessageW")
	pGetWindowTextW     = user32.NewProc("GetWindowTextW")
	pSetWindowTextW     = user32.NewProc("SetWindowTextW")
	pPostMessageW       = user32.NewProc("PostMessageW")
	pLoadCursorW        = user32.NewProc("LoadCursorW")
	pGetModuleHandleW   = kernel32.NewProc("GetModuleHandleW")
	pCreateFontW        = gdi32.NewProc("CreateFontW")
	pInitCommonControls = comctl32.NewProc("InitCommonControls")
)

const (
	wsOverlapped = 0x00C00000
	wsSysMenu    = 0x00080000
	wsMinimize   = 0x00020000
	wsVisible    = 0x10000000
	wsChild      = 0x40000000
	wsBorder     = 0x00800000
	wsTabStop    = 0x00010000
	bsPushButton = 0x00000000
	bsAutoCheck  = 0x00000003
	esAutoHScroll = 0x00000080
	ssLeft       = 0x00000000
	wmDestroy    = 0x0002
	wmCommand    = 0x0111
	wmSetFont    = 0x0030
	bmGetCheck   = 0x00F0
	bmSetCheck   = 0x00F1
	pbmSetPos    = 0x0402
	wmApp        = 0x8000
)

type wndClassEx struct {
	cbSize, style         uint32
	lpfnWndProc           uintptr
	cbClsExtra, cbWndExtra int32
	hInstance, hIcon, hCursor, hbrBackground uintptr
	lpszMenuName, lpszClassName *uint16
	hIconSm               uintptr
}
type msg struct {
	hwnd    uintptr
	message uint32
	wParam  uintptr
	lParam  uintptr
	time    uint32
	pt      [2]int32
}

var (
	hwndMain   uintptr
	children   []uintptr
	fontNormal uintptr
	fontTitle  uintptr
	page       int
	uninstall  bool

	pathEdit, chkDesktop, chkStart, chkLaunch, chkKeep, chkPack uintptr
	progressBar, statusLabel                            uintptr
	installDir                                          string
	optDesktop, optStart, optLaunch, optPack            = true, true, true, true
)

func utf16(s string) *uint16 { p, _ := syscall.UTF16PtrFromString(s); return p }

func create(class, text string, style uint32, x, y, w, h int, id uintptr) uintptr {
	hwnd, _, _ := pCreateWindowExW.Call(0, uintptr(unsafe.Pointer(utf16(class))),
		uintptr(unsafe.Pointer(utf16(text))), uintptr(style|wsChild|wsVisible),
		uintptr(x), uintptr(y), uintptr(w), uintptr(h), hwndMain, id, 0, 0)
	font := fontNormal
	if id == 900 {
		font = fontTitle
	}
	pSendMessageW.Call(hwnd, wmSetFont, font, 1)
	children = append(children, hwnd)
	return hwnd
}
func label(text string, x, y, w, h int) uintptr {
	return create("STATIC", text, ssLeft, x, y, w, h, 0)
}
func titleLabel(text string) uintptr {
	return create("STATIC", text, ssLeft, 28, 22, 540, 34, 900)
}
func button(text string, x, y, w int, id uintptr) uintptr {
	return create("BUTTON", text, bsPushButton|wsTabStop, x, y, w, 34, id)
}
func checkbox(text string, x, y int, checked bool) uintptr {
	h := create("BUTTON", text, bsAutoCheck|wsTabStop, x, y, 480, 24, 0)
	if checked {
		pSendMessageW.Call(h, bmSetCheck, 1, 0)
	}
	return h
}
func checked(h uintptr) bool {
	r, _, _ := pSendMessageW.Call(h, bmGetCheck, 0, 0)
	return r == 1
}
func getText(h uintptr) string {
	buf := make([]uint16, 1024)
	pGetWindowTextW.Call(h, uintptr(unsafe.Pointer(&buf[0])), 1024)
	return syscall.UTF16ToString(buf)
}
func clearPage() {
	for _, c := range children {
		pDestroyWindow.Call(c)
	}
	children = nil
}

func defaultDir() string {
	if uninstall {
		if exe, err := os.Executable(); err == nil {
			return filepath.Dir(exe)
		}
	}
	base := os.Getenv("LOCALAPPDATA")
	if base == "" {
		base, _ = os.UserHomeDir()
	}
	return filepath.Join(base, "Programs", "LIFEOS")
}

func showPage() {
	clearPage()
	if uninstall {
		titleLabel("Uninstall LIFEOS")
		label("This removes LIFEOS (by Koroand) from this laptop:\napp files, shortcuts and the Windows app entry.", 28, 70, 540, 44)
		label("Folder: "+installDir, 28, 122, 540, 22)
		chkKeep = checkbox("Keep my data (lifeos-data.json) — recommended", 28, 160, true)
		button("Uninstall", 372, 330, 110, 201)
		button("Cancel", 492, 330, 90, 202)
		return
	}
	switch page {
	case 0:
		titleLabel("Welcome to LIFEOS Setup")
		label("LIFEOS — Your life, organized.\n\nSigned and published by Koroand.\nLaptop edition with touchscreen and pen support:\ntouchscreen, pen sketch pad, Windows Hello fingerprint lock,\ncamera snapshots, voice brain dump, battery and tablet mode.\n\nThis wizard installs LIFEOS for your user account only.\nNo administrator password needed. Your existing LIFEOS data\nis kept if you are upgrading.", 28, 72, 540, 190)
		button("Next >", 472, 330, 110, 101)
		button("Cancel", 372, 330, 90, 102)
	case 1:
		titleLabel("Install options")
		label("Install LIFEOS in this folder:", 28, 72, 400, 22)
		pathEdit = create("EDIT", installDir, wsBorder|wsTabStop|esAutoHScroll, 28, 98, 540, 28, 0)
		chkDesktop = checkbox("Create a Desktop shortcut", 28, 148, optDesktop)
		chkStart = checkbox("Create a Start Menu shortcut", 28, 180, optStart)
		chkLaunch = checkbox("Launch LIFEOS when setup finishes", 28, 212, optLaunch)
		chkPack = checkbox("Generate the LIFEOS content library (~700 MB photos & icons, by Koroand)", 28, 240, optPack)
		label("Includes: LIFEOS app, Device Centre, wallpapers and icons.\nThe content library is generated on your laptop after install,\nbringing LIFEOS to roughly 700 MB total.", 28, 272, 540, 40)
		button("< Back", 272, 330, 90, 103)
		button("Install", 472, 330, 110, 104)
		button("Cancel", 372, 330, 90, 102)
	case 2:
		titleLabel("Installing LIFEOS…")
		statusLabel = label("Preparing…", 28, 84, 540, 22)
		progressBar = create("msctls_progress32", "", 0, 28, 118, 540, 24, 0)
		pSendMessageW.Call(progressBar, 0x0406, 0, uintptr(100<<16)) // PBM_SETRANGE 0-100
		label("by Koroand", 28, 330, 200, 22)
	case 3:
		titleLabel("LIFEOS is installed 🎉")
		label("LIFEOS by Koroand is ready on your laptop.\n\nOpen it from the Desktop or Start Menu shortcut.\nThe Device Centre (💻 in the menu) unlocks pen, camera,\nvoice and Windows Hello fingerprint features.\n\nTo remove it later: Windows Settings > Apps > LIFEOS.", 28, 72, 540, 170)
		if optLaunch {
			button("Launch LIFEOS", 322, 330, 160, 105)
		}
		button("Finish", 492, 330, 90, 102)
	}
}

func setProgress(pct int, text string) {
	pPostMessageW.Call(hwndMain, wmApp+1, uintptr(pct), 0)
	if statusLabel != 0 {
		pSetWindowTextW.Call(statusLabel, uintptr(unsafe.Pointer(utf16(text))))
	}
}

func makeShortcut(linkPath, target, workDir string) {
	script := fmt.Sprintf(
		"$s=(New-Object -ComObject WScript.Shell).CreateShortcut('%s');"+
			"$s.TargetPath='%s';$s.WorkingDirectory='%s';"+
			"$s.IconLocation='%s,0';$s.Description='LIFEOS by Koroand';$s.Save()",
		strings.ReplaceAll(linkPath, "'", "''"),
		strings.ReplaceAll(target, "'", "''"),
		strings.ReplaceAll(workDir, "'", "''"),
		strings.ReplaceAll(target, "'", "''"))
	exec.Command("powershell", "-NoProfile", "-ExecutionPolicy", "Bypass", "-Command", script).Run()
}

func regAdd(name, value string) {
	exec.Command("reg", "add", `HKCU\Software\Microsoft\Windows\CurrentVersion\Uninstall\LIFEOS`,
		"/v", name, "/t", "REG_SZ", "/d", value, "/f").Run()
}


// stopRunningApp asks a running LIFEOS hub to shut down so its exe
// can be replaced during an upgrade, then waits briefly.
func stopRunningApp() {
	client := &http.Client{Timeout: 600 * time.Millisecond}
	for _, port := range []string{"8765", "8766", "8767"} {
		req, err := http.NewRequest("POST", "http://127.0.0.1:"+port+"/api/shutdown", nil)
		if err != nil {
			continue
		}
		req.Header.Set("Origin", "http://127.0.0.1:"+port)
		if resp, err := client.Do(req); err == nil {
			resp.Body.Close()
		}
	}
	time.Sleep(900 * time.Millisecond)
}

// writeFileReplace writes dest even if a running process holds the
// old file: Windows allows renaming a running exe out of the way.
func writeFileReplace(dest string, b []byte, perm os.FileMode) error {
	if err := os.WriteFile(dest, b, perm); err == nil {
		return nil
	}
	old := dest + ".old"
	os.Remove(old)
	if err := os.Rename(dest, old); err != nil {
		return err
	}
	if err := os.WriteFile(dest, b, perm); err != nil {
		os.Rename(old, dest)
		return err
	}
	os.Remove(old) // best effort; a leftover .old is harmless
	return nil
}

func doInstall() {
	steps := []struct {
		pct  int
		text string
		fn   func() error
	}{
		{5, "Closing running LIFEOS…", func() error { stopRunningApp(); return nil }},
		{10, "Creating folder…", func() error { return os.MkdirAll(installDir, 0o755) }},
		{45, "Copying LIFEOS app…", func() error {
			return fs.WalkDir(payload, "payload", func(path string, d fs.DirEntry, err error) error {
				if err != nil || path == "payload" {
					return err
				}
				rel := strings.TrimPrefix(path, "payload/")
				dest := filepath.Join(installDir, filepath.FromSlash(rel))
				if d.IsDir() {
					return os.MkdirAll(dest, 0o755)
				}
				b, err := payload.ReadFile(path)
				if err != nil {
					return err
				}
				return writeFileReplace(dest, b, 0o644)
			})
		}},
		{60, "Adding uninstaller…", func() error {
			self, err := os.Executable()
			if err != nil {
				return nil
			}
			b, err := os.ReadFile(self)
			if err != nil {
				return nil
			}
			return writeFileReplace(filepath.Join(installDir, "Uninstall.exe"), b, 0o755)
		}},
		{75, "Creating shortcuts…", func() error {
			target := filepath.Join(installDir, "LIFEOS.exe")
			if optDesktop {
				if home, err := os.UserHomeDir(); err == nil {
					makeShortcut(filepath.Join(home, "Desktop", "LIFEOS.lnk"), target, installDir)
				}
			}
			if optStart {
				if appData := os.Getenv("APPDATA"); appData != "" {
					dir := filepath.Join(appData, "Microsoft", "Windows", "Start Menu", "Programs")
					os.MkdirAll(dir, 0o755)
					makeShortcut(filepath.Join(dir, "LIFEOS.lnk"), target, installDir)
				}
			}
			return nil
		}},
		{90, "Registering with Windows…", func() error {
			regAdd("DisplayName", "LIFEOS by Koroand")
			regAdd("Publisher", "Koroand")
			regAdd("DisplayVersion", "1.3.1")
			regAdd("InstallLocation", installDir)
			regAdd("DisplayIcon", filepath.Join(installDir, "LIFEOS.exe"))
			regAdd("UninstallString", `"`+filepath.Join(installDir, "Uninstall.exe")+`" /uninstall`)
			exec.Command("reg", "add", `HKCU\Software\Microsoft\Windows\CurrentVersion\Uninstall\LIFEOS`,
				"/v", "EstimatedSize", "/t", "REG_DWORD", "/d", "10240", "/f").Run()
			return nil
		}},
		{100, "Done", func() error { return nil }},
	}
	for _, st := range steps {
		setProgress(st.pct, st.text)
		if err := st.fn(); err != nil {
			setProgress(st.pct, "Something went wrong: "+err.Error())
			return
		}
	}
	pPostMessageW.Call(hwndMain, wmApp+2, 0, 0)
}

func doUninstall(keepData bool) {
	if home, err := os.UserHomeDir(); err == nil {
		os.Remove(filepath.Join(home, "Desktop", "LIFEOS.lnk"))
	}
	if appData := os.Getenv("APPDATA"); appData != "" {
		os.Remove(filepath.Join(appData, "Microsoft", "Windows", "Start Menu", "Programs", "LIFEOS.lnk"))
	}
	exec.Command("reg", "delete", `HKCU\Software\Microsoft\Windows\CurrentVersion\Uninstall\LIFEOS`, "/f").Run()
	entries, _ := os.ReadDir(installDir)
	for _, e := range entries {
		name := e.Name()
		if keepData && (name == "lifeos-data.json" || name == "lifeos-data.json.bak") {
			continue
		}
		if strings.EqualFold(name, "Uninstall.exe") {
			continue // removed by the cleanup command below
		}
		os.RemoveAll(filepath.Join(installDir, name))
	}
	// Self-delete after exit; keep the folder only if data was kept.
	cleanup := fmt.Sprintf("timeout /t 2 /nobreak >nul & del /q \"%s\"",
		filepath.Join(installDir, "Uninstall.exe"))
	if !keepData {
		cleanup += fmt.Sprintf(" & rmdir \"%s\"", installDir)
	}
	exec.Command("cmd", "/c", cleanup).Start()
}

func wndProc(hwnd uintptr, message uint32, wParam, lParam uintptr) uintptr {
	switch message {
	case wmDestroy:
		pPostQuitMessage.Call(0)
		return 0
	case wmApp + 1:
		if progressBar != 0 {
			pSendMessageW.Call(progressBar, pbmSetPos, wParam, 0)
		}
		return 0
	case wmApp + 2:
		page = 3
		showPage()
		return 0
	case wmCommand:
		switch wParam & 0xFFFF {
		case 101:
			page = 1
			showPage()
		case 102:
			pDestroyWindow.Call(hwnd)
		case 103:
			page = 0
			showPage()
		case 104:
			installDir = strings.TrimSpace(getText(pathEdit))
			if installDir == "" {
				installDir = defaultDir()
			}
			optDesktop, optStart, optLaunch, optPack = checked(chkDesktop), checked(chkStart), checked(chkLaunch), checked(chkPack)
			page = 2
			showPage()
			go doInstall()
		case 105:
			exec.Command(filepath.Join(installDir, "LIFEOS.exe")).Start()
			if optPack {
				exec.Command(filepath.Join(installDir, "LIFEOS-Content-Pack.exe")).Start()
			}
			pDestroyWindow.Call(hwnd)
		case 201:
			doUninstall(checked(chkKeep))
			clearPage()
			titleLabel("LIFEOS removed")
			label("LIFEOS has been uninstalled. Thank you for using it.\n— Koroand", 28, 72, 540, 44)
			button("Close", 492, 330, 90, 102)
		case 202:
			pDestroyWindow.Call(hwnd)
		}
		return 0
	}
	r, _, _ := pDefWindowProcW.Call(hwnd, uintptr(message), wParam, lParam)
	return r
}

func main() {
	for _, a := range os.Args[1:] {
		if a == "/uninstall" || a == "-uninstall" {
			uninstall = true
		}
	}
	installDir = defaultDir()
	pInitCommonControls.Call()
	hInst, _, _ := pGetModuleHandleW.Call(0)
	cursor, _, _ := pLoadCursorW.Call(0, 32512) // IDC_ARROW
	className := utf16("LifeosSetupByKoroand")
	wc := wndClassEx{
		cbSize:        uint32(unsafe.Sizeof(wndClassEx{})),
		lpfnWndProc:   syscall.NewCallback(wndProc),
		hInstance:     hInst,
		hCursor:       cursor,
		hbrBackground: 16, // COLOR_WINDOW+1
		lpszClassName: className,
	}
	pRegisterClassExW.Call(uintptr(unsafe.Pointer(&wc)))
	fontNormal, _, _ = pCreateFontW.Call(17, 0, 0, 0, 400, 0, 0, 0, 1, 0, 0, 0, 0,
		uintptr(unsafe.Pointer(utf16("Segoe UI"))))
	fontTitle, _, _ = pCreateFontW.Call(26, 0, 0, 0, 700, 0, 0, 0, 1, 0, 0, 0, 0,
		uintptr(unsafe.Pointer(utf16("Segoe UI"))))
	title := "LIFEOS Setup — by Koroand"
	if uninstall {
		title = "Uninstall LIFEOS — by Koroand"
	}
	hwndMain, _, _ = pCreateWindowExW.Call(0, uintptr(unsafe.Pointer(className)),
		uintptr(unsafe.Pointer(utf16(title))),
		uintptr(wsOverlapped|wsSysMenu|wsMinimize),
		220, 160, 620, 430, 0, 0, hInst, 0)
	pShowWindow.Call(hwndMain, 5) // SW_SHOW
	pUpdateWindow.Call(hwndMain)
	showPage()
	var m msg
	for {
		r, _, _ := pGetMessageW.Call(uintptr(unsafe.Pointer(&m)), 0, 0, 0)
		if int32(r) <= 0 {
			break
		}
		pTranslateMessage.Call(uintptr(unsafe.Pointer(&m)))
		pDispatchMessageW.Call(uintptr(unsafe.Pointer(&m)))
	}
}
