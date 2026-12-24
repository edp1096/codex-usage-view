package main

import (
	"math"
	"unsafe"
)

func paint() {
	if draw.target == nil {
		draw.makeTarget(hwnd, int32(px(width)), int32(px(height)))
	}
	draw.target.call(48)
	drawUI()
	if int32(draw.target.call(49, 0, 0)) < 0 {
		draw.drop()
		refreshView()
	}
}
func quit() { api("DestroyWindow", hwnd) }

// Change the native window only for a change to the connected set or display.
func syncLayout() {
	if hwnd == 0 || page != home || session == nil {
		return
	}
	var pos bounds
	api("GetWindowRect", hwnd, uintptr(unsafe.Pointer(&pos)))
	dpi := api("GetDpiForWindow", hwnd)
	work := monitorWork(&pos)
	if height != fitHeight(requestedHeight(), int(work.b-work.t), dpi) {
		sizeWindow(&pos, dpi)
	}
	dashboardScroll = min(dashboardScroll, dashboardMaxScroll())
	rememberHeight()
}

func clipViewport(render func()) {
	clip := rect{0, barHeight, width, float32(height - footerHeight)}
	draw.target.call(45, uintptr(unsafe.Pointer(&clip)), 1) // PushAxisAlignedClip

	render()

	draw.target.call(46) // PopAxisAlignedClip
}
func windowBar() {
	box(0, 0, float32(width), barHeight, 0, 0x151722)
	box(0, barHeight-1, float32(width), 1, 0, 0x2a2d3c)
	logo(9, 9)
	label(39, 0, 70, barHeight, 13, true, 0, white, "Usage View")
	windowToggle(108, "항상 위에 표시", "pin", prefs.AlwaysOnTop, toggleTopmost)
	windowToggle(142, "화면 가장자리에 붙이기", "magnet", prefs.Snap, toggleSnap)
	if page == home {
		iconButton(176, 3, 34, "새로 고침", "\ue72c", mint, false, poll)
		iconButton(210, 3, 34, "잠금", "\ue72e", 0xc8bcff, false, showLock)
	}
	tool(float32(width)-72, 0, 36, barHeight-1, "최소화", "\ue921", func() { api("ShowWindow", hwnd, 6) })
	tool(float32(width)-36, 0, 36, barHeight-1, "닫기", "\ue8bb", func() { api("PostMessageW", hwnd, 0x10, 0, 0) })
}

// Direct2D passes each two-float point in a single Windows x64 register.
func stroke(x1, y1, x2, y2, weight float32, c int) {
	pack := func(x, y float32) uintptr { return uintptr(math.Float32bits(x)) | uintptr(math.Float32bits(y))<<32 }
	draw.target.call(15, pack(x1, y1), pack(x2, y2), ink(c), uintptr(math.Float32bits(weight)), 0)
	for _, p := range [][2]float32{{x1, y1}, {x2, y2}} {
		box(p[0]-weight/2, p[1]-weight/2, weight, weight, weight/2, c)
	}
}

func positionEdit(i int, h uintptr) {
	y, w := inputLayout(i)
	api("MoveWindow", h, px(26), px(y+7), px(w-20), px(21), 1)
}

func inputBox(i int) {
	top, span := inputLayout(i)
	y, w := float32(top), float32(span)
	border := edge
	if api("GetFocus") == edit[i] {
		border = mint
	}
	box(16, y, w, 34, 6, border)
	box(17, y+1, w-2, 32, 5, 0x1d202c)
	hits = append(hits, hit{rect{16, y, 16 + w, y + 34}, func() { api("SetFocus", edit[i]) }, 32513})
}

func confirm(text string, yes func()) {
	if api("MessageBoxW", hwnd, uintptr(unsafe.Pointer(u(text))), uintptr(unsafe.Pointer(u(names[slot]))), 0x124) == 6 {
		yes()
	}
}
func pollNotifier() func() {
	window := hwnd
	return func() { api("PostMessageW", window, 0x8001, 0, 0) }
}
func captureScroll(h uintptr) { api("SetCapture", h) }
func releaseScroll() {
	if api("GetCapture") == hwnd {
		api("ReleaseCapture")
	}
}
