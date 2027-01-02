//go:build windows

// LIFEOS Content Library generator — by Koroand.
// Generates ~700 MiB of 4K photos (BMP) plus an icon set directly on
// the laptop, so the pack never has to be downloaded.
package main

import (
	"bufio"
	"encoding/binary"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"sync/atomic"
	"syscall"
	"unsafe"
)

var (
	user32   = syscall.NewLazyDLL("user32.dll")
	kernel32 = syscall.NewLazyDLL("kernel32.dll")
	gdi32    = syscall.NewLazyDLL("gdi32.dll")
	comctl32 = syscall.NewLazyDLL("comctl32.dll")

	pRegisterClassExW    = user32.NewProc("RegisterClassExW")
	pCreateWindowExW     = user32.NewProc("CreateWindowExW")
	pDefWindowProcW      = user32.NewProc("DefWindowProcW")
	pShowWindow          = user32.NewProc("ShowWindow")
	pUpdateWindow        = user32.NewProc("UpdateWindow")
	pGetMessageW         = user32.NewProc("GetMessageW")
	pTranslateMessage    = user32.NewProc("TranslateMessage")
	pDispatchMessageW    = user32.NewProc("DispatchMessageW")
	pPostQuitMessage     = user32.NewProc("PostQuitMessage")
	pDestroyWindow       = user32.NewProc("DestroyWindow")
	pSendMessageW        = user32.NewProc("SendMessageW")
	pSetWindowTextW      = user32.NewProc("SetWindowTextW")
	pPostMessageW        = user32.NewProc("PostMessageW")
	pLoadCursorW         = user32.NewProc("LoadCursorW")
	pGetModuleHandleW    = kernel32.NewProc("GetModuleHandleW")
	pGetDiskFreeSpaceExW = kernel32.NewProc("GetDiskFreeSpaceExW")
	pCreateFontW         = gdi32.NewProc("CreateFontW")
	pInitCommonControls  = comctl32.NewProc("InitCommonControls")
)

const (
	wsOverlapped = 0x00C00000
	wsSysMenu    = 0x00080000
	wsMinimize   = 0x00020000
	wsVisible    = 0x10000000
	wsChild      = 0x40000000
	wsTabStop    = 0x00010000
	wmDestroy    = 0x0002
	wmCommand    = 0x0111
	wmSetFont    = 0x0030
	pbmSetPos    = 0x0402
	wmApp        = 0x8000

	imgW, imgH   = 3840, 2160
	targetBytes  = int64(700) << 20 // ~700 MiB content library
)

type wndClassEx struct {
	cbSize, style          uint32
	lpfnWndProc            uintptr
	cbClsExtra, cbWndExtra int32
	hInstance, hIcon, hCursor, hbrBackground uintptr
	lpszMenuName, lpszClassName *uint16
	hIconSm                uintptr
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
	hwndMain, progressBar, statusLabel uintptr
	fontNormal, fontTitle              uintptr
	cancelled                          atomic.Bool
	running                            atomic.Bool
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
	return hwnd
}
func setStatus(text string, pct int) {
	pPostMessageW.Call(hwndMain, wmApp+1, uintptr(pct), 0)
	if statusLabel != 0 {
		pSetWindowTextW.Call(statusLabel, uintptr(unsafe.Pointer(utf16(text))))
	}
}

func packDir() string {
	installed := filepath.Join(os.Getenv("LOCALAPPDATA"), "Programs", "LIFEOS")
	if _, err := os.Stat(filepath.Join(installed, "LIFEOS.exe")); err == nil {
		return filepath.Join(installed, "Content-Library")
	}
	if exe, err := os.Executable(); err == nil {
		return filepath.Join(filepath.Dir(exe), "Content-Library")
	}
	return "Content-Library"
}
func freeBytes(dir string) uint64 {
	var free, total, totalFree uint64
	root := filepath.VolumeName(dir) + `\`
	pGetDiskFreeSpaceExW.Call(uintptr(unsafe.Pointer(utf16(root))),
		uintptr(unsafe.Pointer(&free)), uintptr(unsafe.Pointer(&total)),
		uintptr(unsafe.Pointer(&totalFree)))
	return free
}
func dirSize(dir string) int64 {
	var sum int64
	filepath.Walk(dir, func(_ string, info os.FileInfo, err error) error {
		if err == nil && !info.IsDir() {
			sum += info.Size()
		}
		return nil
	})
	return sum
}

// writePhoto writes one 4K 24-bit BMP with a unique gradient scene.
func writePhoto(path string, seed int) (int64, error) {
	f, err := os.Create(path)
	if err != nil {
		return 0, err
	}
	defer f.Close()
	w := bufio.NewWriterSize(f, 1<<20)
	rowBytes := imgW * 3
	dataSize := rowBytes * imgH
	fileSize := 54 + dataSize
	hdr := make([]byte, 54)
	hdr[0], hdr[1] = 'B', 'M'
	binary.LittleEndian.PutUint32(hdr[2:], uint32(fileSize))
	binary.LittleEndian.PutUint32(hdr[10:], 54)
	binary.LittleEndian.PutUint32(hdr[14:], 40)
	binary.LittleEndian.PutUint32(hdr[18:], imgW)
	binary.LittleEndian.PutUint32(hdr[22:], imgH)
	binary.LittleEndian.PutUint16(hdr[26:], 1)
	binary.LittleEndian.PutUint16(hdr[28:], 24)
	binary.LittleEndian.PutUint32(hdr[34:], uint32(dataSize))
	if _, err := w.Write(hdr); err != nil {
		return 0, err
	}
	// Palette rotates per photo.
	hue := float64(seed%360) * math.Pi / 180
	c1 := [3]float64{0.5 + 0.5*math.Sin(hue), 0.5 + 0.5*math.Sin(hue+2.1), 0.5 + 0.5*math.Sin(hue+4.2)}
	c2 := [3]float64{1 - c1[0], 1 - c1[1], 1 - c1[2]}
	row := make([]byte, rowBytes)
	for y := 0; y < imgH; y++ {
		t := float64(y) / imgH
		wave := 0.08 * math.Sin(float64(y)/90+float64(seed))
		for x := 0; x < imgW; x++ {
			u := float64(x) / imgW
			mix := (t + u) / 2
			glow := math.Exp(-((u-0.7)*(u-0.7)+(t-0.3)*(t-0.3))*6) * 0.35
			for ch := 0; ch < 3; ch++ {
				v := c1[ch]*(1-mix) + c2[ch]*mix + wave + glow
				if v < 0 {
					v = 0
				}
				if v > 1 {
					v = 1
				}
				row[x*3+2-ch] = byte(v * 255) // BGR
			}
		}
		if _, err := w.Write(row); err != nil {
			return 0, err
		}
	}
	if err := w.Flush(); err != nil {
		return 0, err
	}
	return int64(fileSize), nil
}

func generate() {
	defer running.Store(false)
	dir := packDir()
	photos := filepath.Join(dir, "Photos-4K")
	icons := filepath.Join(dir, "Icons")
	os.MkdirAll(photos, 0o755)
	os.MkdirAll(icons, 0o755)
	existing := dirSize(dir)
	if existing >= targetBytes {
		setStatus(fmt.Sprintf("Already complete: %.2f GiB in %s", float64(existing)/(1<<30), dir), 100)
		return
	}
	if free := freeBytes(dir); free < uint64(targetBytes-existing)+(1<<30) {
		setStatus(fmt.Sprintf("Not enough free space: need about %.1f GiB free (safety margin included).",
			float64(targetBytes-existing+(1<<30))/(1<<30)), 0)
		return
	}
	// Icon set: 512 gradient tiles as BMP icons.
	for i := 0; i < 64; i++ {
		p := filepath.Join(icons, fmt.Sprintf("lifeos-icon-%03d.bmp", i+1))
		if _, err := os.Stat(p); err == nil {
			continue
		}
		f, err := os.Create(p)
		if err != nil {
			break
		}
		const s = 512
		hdr := make([]byte, 54)
		hdr[0], hdr[1] = 'B', 'M'
		binary.LittleEndian.PutUint32(hdr[2:], uint32(54+s*s*3))
		binary.LittleEndian.PutUint32(hdr[10:], 54)
		binary.LittleEndian.PutUint32(hdr[14:], 40)
		binary.LittleEndian.PutUint32(hdr[18:], s)
		binary.LittleEndian.PutUint32(hdr[22:], s)
		binary.LittleEndian.PutUint16(hdr[26:], 1)
		binary.LittleEndian.PutUint16(hdr[28:], 24)
		f.Write(hdr)
		row := make([]byte, s*3)
		for y := 0; y < s; y++ {
			for x := 0; x < s; x++ {
				row[x*3] = byte((x + i*4) % 256)
				row[x*3+1] = byte((y + i*7) % 256)
				row[x*3+2] = byte((x + y + i*11) % 256)
			}
			f.Write(row)
		}
		f.Close()
	}
	total := dirSize(dir)
	n := 0
	for total < targetBytes {
		if cancelled.Load() {
			setStatus(fmt.Sprintf("Cancelled at %.2f GiB. Run again to continue where it stopped.",
				float64(total)/(1<<30)), int(total*100/targetBytes))
			return
		}
		n++
		path := filepath.Join(photos, fmt.Sprintf("lifeos-photo-%04d.bmp", n))
		if st, err := os.Stat(path); err == nil && st.Size() > 1<<20 {
			continue // already generated in a previous run
		}
		size, err := writePhoto(path, n*7)
		if err != nil {
			setStatus("Stopped: "+err.Error(), int(total*100/targetBytes))
			return
		}
		total += size
		setStatus(fmt.Sprintf("Generating 4K photos… %.2f / 0.68 GiB (%d photos)",
			float64(total)/(1<<30), n), int(total*100/targetBytes))
	}
	os.WriteFile(filepath.Join(dir, "README-Koroand.txt"),
		[]byte("LIFEOS Content Library by Koroand.\n4K photos in Photos-4K, icons in Icons.\nDelete this folder any time to reclaim the space.\n"), 0o644)
	setStatus(fmt.Sprintf("Done 🎉 %.2f GiB generated in %s", float64(dirSize(dir))/(1<<30), dir), 100)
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
	case wmCommand:
		switch wParam & 0xFFFF {
		case 101: // generate
			if running.CompareAndSwap(false, true) {
				cancelled.Store(false)
				go generate()
			}
		case 102: // cancel / close
			if running.Load() {
				cancelled.Store(true)
			} else {
				pDestroyWindow.Call(hwnd)
			}
		case 103: // delete pack
			if !running.Load() {
				os.RemoveAll(packDir())
				setStatus("Content pack deleted. Space reclaimed.", 0)
			}
		}
		return 0
	}
	r, _, _ := pDefWindowProcW.Call(hwnd, uintptr(message), wParam, lParam)
	return r
}

func main() {
	pInitCommonControls.Call()
	hInst, _, _ := pGetModuleHandleW.Call(0)
	cursor, _, _ := pLoadCursorW.Call(0, 32512)
	className := utf16("LifeosPackByKoroand")
	wc := wndClassEx{
		cbSize:        uint32(unsafe.Sizeof(wndClassEx{})),
		lpfnWndProc:   syscall.NewCallback(wndProc),
		hInstance:     hInst,
		hCursor:       cursor,
		hbrBackground: 16,
		lpszClassName: className,
	}
	pRegisterClassExW.Call(uintptr(unsafe.Pointer(&wc)))
	fontNormal, _, _ = pCreateFontW.Call(17, 0, 0, 0, 400, 0, 0, 0, 1, 0, 0, 0, 0,
		uintptr(unsafe.Pointer(utf16("Segoe UI"))))
	fontTitle, _, _ = pCreateFontW.Call(26, 0, 0, 0, 700, 0, 0, 0, 1, 0, 0, 0, 0,
		uintptr(unsafe.Pointer(utf16("Segoe UI"))))
	hwndMain, _, _ = pCreateWindowExW.Call(0, uintptr(unsafe.Pointer(className)),
		uintptr(unsafe.Pointer(utf16("LIFEOS Content Library — by Koroand"))),
		uintptr(wsOverlapped|wsSysMenu|wsMinimize),
		220, 160, 640, 430, 0, 0, hInst, 0)
	pShowWindow.Call(hwndMain, 5)
	pUpdateWindow.Call(hwndMain)
	create("STATIC", "LIFEOS Content Library", 0, 28, 22, 560, 34, 900)
	create("STATIC", "By Koroand. This generates the full content library (~700 MB) directly\n"+
		"on your laptop: 4K photos (3840×2160) plus an icon set,\n"+
		"in the LIFEOS Content-Library folder. No download needed.\n\n"+
		"It needs about 1 GiB free and takes a few minutes.\n"+
		"You can cancel and resume, and delete the pack any time\n"+
		"to reclaim the space.", 0, 28, 70, 560, 130, 0)
	statusLabel = create("STATIC", "Ready.", 0, 28, 216, 560, 22, 0)
	progressBar = create("msctls_progress32", "", 0, 28, 244, 560, 24, 0)
	pSendMessageW.Call(progressBar, 0x0406, 0, uintptr(100<<16))
	create("BUTTON", "Generate content library", wsTabStop, 28, 330, 190, 38, 101)
	create("BUTTON", "Delete pack", wsTabStop, 232, 330, 130, 38, 103)
	create("BUTTON", "Cancel / Close", wsTabStop, 452, 330, 140, 38, 102)
	if existing := dirSize(packDir()); existing > 0 {
		setStatus(fmt.Sprintf("Existing pack: %.2f GiB. Generate continues to ~700 MB.",
			float64(existing)/(1<<30)), int(existing*100/targetBytes))
	}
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
