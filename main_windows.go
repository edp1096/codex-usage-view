package main

import (
	"golang.org/x/sys/windows"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"syscall"
	"time"
	"unsafe"
)

var user = windows.NewLazySystemDLL("user32.dll")
var gdi = windows.NewLazySystemDLL("gdi32.dll")
var shell = windows.NewLazySystemDLL("shell32.dll")

//go:uintptrescapes
func api(n string, args ...uintptr) uintptr { r, _, _ := user.NewProc(n).Call(args...); return r }

type point struct{ x, y int32 }
type bounds struct{ l, t, r, b int32 }
type msg struct {
	win  uintptr
	id   uint32
	w, l uintptr
	time uint32
	pt   point
	priv uint32
}
type wclass struct {
	size, style            uint32
	proc                   uintptr
	extra, extra2          int32
	inst, icon, cursor, bg uintptr
	menu, name             *uint16
	small                  uintptr
}

var (
	hwnd, instance, icon, font, bg, taskbar uintptr
	edit                                    [2]uintptr
	scale                                   float32 = 1
	dir                                     string
)

// WS_POPUP | WS_CLIPCHILDREN | WS_SYSMENU | WS_MINIMIZEBOX.
// The entire window is client area. Retain Alt+Space and taskbar minimize.
const style = 0x820a0000

func px(n int) uintptr { return uintptr(float32(n)*scale + 0.5) }
func refreshView()     { api("InvalidateRect", hwnd, 0, 0) }
func alert(s string) {
	api("MessageBoxW", hwnd, uintptr(unsafe.Pointer(u(s))), uintptr(unsafe.Pointer(u("Usage View"))), 0x10)
}
func main() {
	runtime.LockOSThread()
	path, err := os.Executable()
	if err != nil {
		return
	}
	dir = filepath.Join(filepath.Dir(path), "data")
	if os.MkdirAll(dir, 0700) != nil {
		alert("실행 폴더에 data 폴더를 만들 수 없습니다.")
		return
	}
	lock, e := windows.CreateFile(u(filepath.Join(dir, "usage.lock")), windows.GENERIC_WRITE, 0, nil, windows.OPEN_ALWAYS, windows.FILE_ATTRIBUTE_NORMAL, 0)
	if e != nil {
		alert("이미 실행 중이거나 폴더에 쓸 수 없습니다. 트레이를 확인하세요.")
		return
	}
	defer windows.CloseHandle(lock)
	launch(nil)
}
func launch(smoke func()) {
	prefs = loadWindowPrefs()
	height = requestedHeight()
	if p := user.NewProc("SetProcessDpiAwarenessContext"); p.Find() == nil {
		p.Call(^uintptr(3))
	}
	instance, _, _ = windows.NewLazySystemDLL("kernel32.dll").NewProc("GetModuleHandleW").Call(0)
	taskbar = api("RegisterWindowMessageW", uintptr(unsafe.Pointer(u("TaskbarCreated"))))
	icon = makeIcon()
	defer api("DestroyIcon", icon)
	wc := wclass{proc: syscall.NewCallback(windowProc), inst: instance, icon: icon, small: icon, cursor: api("LoadCursorW", 0, 32512), name: u("UsageViewPortable")}
	wc.size = uint32(unsafe.Sizeof(wc))
	if api("RegisterClassExW", uintptr(unsafe.Pointer(&wc))) == 0 {
		panic("window class")
	}
	defer api("UnregisterClassW", uintptr(unsafe.Pointer(wc.name)), instance)
	hwnd = api("CreateWindowExW", 0x40000, uintptr(unsafe.Pointer(wc.name)), uintptr(unsafe.Pointer(u("Usage View"))), style, 0, 0, uintptr(width), uintptr(height), 0, 0, instance, 0)
	if hwnd == 0 {
		panic("window")
	}
	defer func() {
		if api("IsWindow", hwnd) != 0 {
			api("DestroyWindow", hwnd)
		}
		draw.close()
		draw = canvas{}
		gdi.NewProc("DeleteObject").Call(font)
		gdi.NewProc("DeleteObject").Call(bg)
		hwnd, font, bg, icon = 0, 0, 0, 0
		edit = [2]uintptr{}
		hits = nil
	}()
	dwm := windows.NewLazySystemDLL("dwmapi.dll").NewProc("DwmSetWindowAttribute")
	var dark, rounded uint32 = 1, 2
	dwm.Call(hwnd, 20, uintptr(unsafe.Pointer(&dark)), 4)
	dwm.Call(hwnd, 33, uintptr(unsafe.Pointer(&rounded)), 4)
	bg, _, _ = gdi.NewProc("CreateSolidBrush").Call(0x2c201d)
	for i := range edit {
		edit[i] = api("CreateWindowExW", 0, uintptr(unsafe.Pointer(u("EDIT"))), 0, 0x400100a0, 0, 0, 100, 25, hwnd, uintptr(100+i), instance, 0)
		api("SendMessageW", edit[i], 0xc5, 16384, 0)
	}
	sizeWindow(nil, api("GetDpiForWindow", hwnd))
	if prefs.AlwaysOnTop && !setTopmost(true) {
		prefs.AlwaysOnTop = false
	}
	draw.init(hwnd, int32(px(width)), int32(px(height)))
	showLock()
	if smoke != nil {
		smoke()
		return
	}
	tray(0)
	api("ShowWindow", hwnd, 5)
	api("SetFocus", edit[0])
	api("SetTimer", hwnd, 1, 1000, 0)
	var m msg
	for int32(api("GetMessageW", uintptr(unsafe.Pointer(&m)), 0, 0, 0)) > 0 {
		if m.id == 0x100 {
			switch m.w {
			case 13:
				submit()
				continue
			case 27:
				back()
				continue
			case 9:
				if page == locked && creating {
					if m.win == edit[0] {
						api("SetFocus", edit[1])
					} else {
						api("SetFocus", edit[0])
					}
					continue
				}
			}
		}
		api("TranslateMessage", uintptr(unsafe.Pointer(&m)))
		api("DispatchMessageW", uintptr(unsafe.Pointer(&m)))
	}
}
func monitorWork(suggested *bounds) bounds {
	var monitor uintptr
	if suggested == nil {
		monitor = api("MonitorFromWindow", hwnd, 2)
	} else {
		monitor = api("MonitorFromRect", uintptr(unsafe.Pointer(suggested)), 2)
	}
	var info struct {
		size         uint32
		screen, work bounds
		flags        uint32
	}
	info.size = uint32(unsafe.Sizeof(info))
	if api("GetMonitorInfoW", monitor, uintptr(unsafe.Pointer(&info))) == 0 {
		api("SystemParametersInfoW", 48, 0, uintptr(unsafe.Pointer(&info.work)), 0)
	}
	return info.work
}
func sizeWindow(suggested *bounds, dpi uintptr) {
	fitWindow(suggested, dpi, monitorWork(suggested))
}
func fitWindow(suggested *bounds, dpi uintptr, work bounds) {
	height = fitHeight(requestedHeight(), int(work.b-work.t), dpi)
	hits = nil
	hot, pressed = rect{}, rect{}
	resetHistoryScroll()
	dashboardScroll = min(dashboardScroll, dashboardMaxScroll())
	// Measure the nonclient area before fitting the layout to this display.
	var frame bounds
	api("AdjustWindowRectExForDpi", uintptr(unsafe.Pointer(&frame)), style, 0, 0, dpi)
	fw, fh := frame.r-frame.l, frame.b-frame.t
	scale = min(float32(dpi)/96, float32(max(1, work.r-work.l-fw))/float32(width), float32(max(1, (work.b-work.t)*85/100-fh))/float32(height))
	w, h := int32(px(width))+fw, int32(px(height))+fh
	x, y := (work.r+work.l-w)/2, (work.b+work.t-h)/2
	if suggested != nil {
		x = max(work.l, min(suggested.l, work.r-w))
		y = max(work.t, min(suggested.t, work.b-h))
	}
	api("SetWindowPos", hwnd, 0, uintptr(x), uintptr(y), uintptr(w), uintptr(h), 0x14)
	old := font
	font, _, _ = gdi.NewProc("CreateFontW").Call(0-px(15), 0, 0, 0, 400, 0, 0, 0, 1, 0, 0, 5, 0, uintptr(unsafe.Pointer(u("Segoe UI"))))
	for i, h := range edit {
		api("SendMessageW", h, 0x30, font, 1)
		positionEdit(i, h)
	}
	if old != 0 {
		gdi.NewProc("DeleteObject").Call(old)
	}
	if draw.target != nil {
		draw.drop()
	}
}
func field(i int) string {
	buf := make([]uint16, 16385)
	api("GetWindowTextW", edit[i], uintptr(unsafe.Pointer(&buf[0])), uintptr(len(buf)))
	defer clear(buf)
	return windows.UTF16ToString(buf)
}
func fields(n int) {
	hits = nil
	hot, pressed = rect{}, rect{}
	resetHistoryScroll()
	syncLayout()
	for i, h := range edit {
		api("SetWindowTextW", h, 0)
		api("SendMessageW", h, 0xcd, 0, 0)
		api("ShowWindow", h, 0)
		if i < n {
			positionEdit(i, h)
			api("ShowWindow", h, 5)
		}
	}
	if api("IsWindowVisible", hwnd) == 0 {
		refreshView()
		return
	}
	if n > 0 {
		api("SetFocus", edit[0])
	} else {
		api("SetFocus", hwnd)
	}
	refreshView()
}
func sanitized(s string) string { return strings.ReplaceAll(s, "\x00", "") }
func windowProc(h, m, w, l uintptr) uintptr {
	switch m {
	case 0x232, 0x7e, 0x1a: // Exit size/move, display or work area change
		if h == hwnd && font != 0 && api("IsIconic", h) == 0 {
			var pos bounds
			api("GetWindowRect", h, uintptr(unsafe.Pointer(&pos)))
			work := monitorWork(&pos)
			dpi := api("GetDpiForWindow", h)
			if m != 0x232 || height != fitHeight(requestedHeight(), int(work.b-work.t), dpi) {
				fitWindow(&pos, dpi, work)
				rememberHeight()
				refreshView()
			}
		}
	case 0x216: // WM_MOVING
		if prefs.Snap {
			return snapMoving(l)
		}
	case 0x84: // WM_NCHITTEST uses signed screen coordinates.
		p := point{int32(int16(l)), int32(int16(l >> 16))}
		if api("ScreenToClient", h, uintptr(unsafe.Pointer(&p))) != 0 {
			x, y := float32(p.x)/scale, float32(p.y)/scale
			if y >= 0 && y < barHeight && x >= 0 && x < float32(width) && buttonAt(x, y) == nil {
				return 2
			} // HTCAPTION
		}
		return 1
	case 7: // WM_SETFOCUS, including restore from the tray
		if (page == locked || page == settings) && edit[0] != 0 && api("IsWindowVisible", edit[0]) != 0 {
			api("SetFocus", edit[0])
		}
		return 0
	case 0x14:
		return 1
	case 0xf:
		var ps [96]byte
		api("BeginPaint", h, uintptr(unsafe.Pointer(&ps[0])))
		if draw.factory != nil {
			paint()
		}
		api("EndPaint", h, uintptr(unsafe.Pointer(&ps[0])))
		return 0
	case 0x133:
		gdi.NewProc("SetTextColor").Call(w, 0xffffff)
		gdi.NewProc("SetBkColor").Call(w, 0x2c201d)
		return bg
	case 0x111: // Repaint the focus ring when a native edit gains or loses focus.
		if h == hwnd && (w>>16 == 0x100 || w>>16 == 0x200) {
			refreshView()
		}
		return 0
	case 0x2e0:
		var suggested bounds
		if font != 0 && l != 0 && api("CopyRect", uintptr(unsafe.Pointer(&suggested)), l) != 0 {
			sizeWindow(&suggested, w&0xffff)
			rememberHeight()
			refreshView()
		}
		return 0
	case 0x2a3: // WM_MOUSELEAVE
		tracking = false
		setHot(rect{})
		return 0
	case 0x20a: // WM_MOUSEWHEEL
		if page == records || page == home {
			wheelHistory(int(int16(w >> 16)))
			return 0
		}
	case 0x215: // WM_CAPTURECHANGED
		cancelScrollDrag()
		pressed = rect{}
		refreshView()
		return 0
	case 0x200, 0x201, 0x202:
		x, y := float32(int16(l))/scale, float32(int16(l>>16))/scale
		if page == home && dashboardPointer(h, m, x, y) {
			return 0
		}
		if page == records && historyPointer(h, m, x, y) {
			return 0
		}
		b := buttonAt(x, y)
		if m == 0x202 {
			fire := b != nil && pressed == b.rect
			pressed = rect{}
			if api("GetCapture") == h {
				api("ReleaseCapture")
			}
			if fire {
				b.action()
			}
			if hwnd != 0 {
				refreshView()
			}
			return 0
		}
		if b == nil {
			setHot(rect{})
			return 0
		}
		if !tracking {
			event := struct {
				size, flags uint32
				window      uintptr
				hoverTime   uint32
			}{flags: 2, window: h}
			event.size = uint32(unsafe.Sizeof(event))
			tracking = api("TrackMouseEvent", uintptr(unsafe.Pointer(&event))) != 0
		}
		if m == 0x201 {
			pressed = b.rect
			api("SetCapture", h)
			refreshView()
		}
		setHot(b.rect)
		api("SetCursor", api("LoadCursorW", 0, b.cursor))
		return 0
	case 0x113:
		if session != nil && time.Now().After(next) {
			poll()
		}
		if page == home && api("IsWindowVisible", hwnd) != 0 && api("IsIconic", hwnd) == 0 && time.Now().Unix()/15 != lastTick {
			lastTick = time.Now().Unix() / 15
			refreshView()
		}
		return 0
	case 0x8001:
		receive()
		return 0
	case loginMessage:
		receiveLogin()
		return 0
	case 0x8002:
		if l == 0x202 {
			api("ShowWindow", h, 9)
			api("SetForegroundWindow", h)
		}
		if l == 0x205 {
			trayMenu()
		}
		return 0
	case 0x10:
		if hasTray {
			if page == locked {
				showLock()
			} else if page == settings {
				back()
			}
			api("ShowWindow", h, 0)
		} else {
			api("DestroyWindow", h)
		}
		return 0
	case 2:
		tray(2)
		shutdown()
		loginWorkers.Wait()
		warnCleanup()
		api("PostQuitMessage", 0)
		return 0
	}
	if m == taskbar && taskbar != 0 {
		tray(0)
		return 0
	}
	return api("DefWindowProcW", h, m, w, l)
}

var hasTray bool
var lastTick int64

func tray(action uintptr) {
	var n struct {
		size                uint32
		win                 uintptr
		id, flags, callback uint32
		icon                uintptr
		tip                 [128]uint16
		pad                 [700]byte
	}
	n.size = 976
	n.win = hwnd
	n.id = 1
	n.flags = 7
	n.callback = 0x8002
	n.icon = icon
	copy(n.tip[:], syscall.StringToUTF16("Usage View"))
	ok, _, _ := shell.NewProc("Shell_NotifyIconW").Call(action, uintptr(unsafe.Pointer(&n)))
	hasTray = ok != 0 && action != 2
}
func trayMenu() {
	menu := api("CreatePopupMenu")
	defer api("DestroyMenu", menu)
	for i, s := range []string{"열기", "항상 위에 표시", "화면 가장자리에 붙이기", "잠금", "종료"} {
		var flags uintptr
		if (i == 1 && prefs.AlwaysOnTop) || (i == 2 && prefs.Snap) {
			flags = 8
		}
		api("AppendMenuW", menu, flags, uintptr(i+1), uintptr(unsafe.Pointer(u(s))))
	}
	var p point
	api("GetCursorPos", uintptr(unsafe.Pointer(&p)))
	api("SetForegroundWindow", hwnd)
	switch api("TrackPopupMenu", menu, 0x102, uintptr(p.x), uintptr(p.y), 0, hwnd, 0) {
	case 1:
		api("ShowWindow", hwnd, 9)
		api("SetForegroundWindow", hwnd)
	case 2:
		toggleTopmost()
	case 3:
		toggleSnap()
	case 4:
		showLock()
	case 5:
		api("DestroyWindow", hwnd)
	}
}

var prefs windowPrefs

func setTopmost(on bool) bool {
	z := ^uintptr(1) // HWND_NOTOPMOST
	if on {
		z = ^uintptr(0)
	} // HWND_TOPMOST
	// Preserve position, size, activation and owner order. Suppress WM_WINDOWPOSCHANGING.
	const flags = 0x01 | 0x02 | 0x10 | 0x200 | 0x400
	return api("SetWindowPos", hwnd, z, 0, 0, 0, 0, flags) != 0 && (api("GetWindowLongW", hwnd, ^uintptr(19))&8 != 0) == on
}

func toggleTopmost() {
	if !setTopmost(!prefs.AlwaysOnTop) {
		alert("창 고정 상태를 변경하지 못했습니다.")
		return
	}
	prefs.AlwaysOnTop = !prefs.AlwaysOnTop
	storeWindowPrefs()
}
func toggleSnap() {
	prefs.Snap = !prefs.Snap
	storeWindowPrefs()
}
func storeWindowPrefs() {
	refreshView()
	if saveWindowPrefs(prefs) != nil {
		alert("창 설정을 저장하지 못했습니다. 이번 실행에만 적용됩니다.")
	}
}
func makeIcon() uintptr {
	var mask [128]byte
	var data [1024]uint32
	for y := 0; y < 32; y++ {
		for x := 0; x < 32; x++ {
			v := uint32(0xff111b28)
			if x >= 5 && x <= 26 && y >= 5 && y < 27 && (x-5)%8 < 6 && y >= 17-(x-5)/8*6 {
				v = 0xff64e3c1
			}
			data[y*32+x] = v
		}
	}
	return api("CreateIcon", instance, 32, 32, 1, 32, uintptr(unsafe.Pointer(&mask[0])), uintptr(unsafe.Pointer(&data[0])))
}
