package main

import (
	"fmt"
	"gioui.org/app"
	"gioui.org/f32"
	"gioui.org/io/event"
	"gioui.org/io/key"
	"gioui.org/io/pointer"
	"gioui.org/io/system"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/op/clip"
	"gioui.org/unit"
	"gioui.org/widget"
	"gioui.org/widget/material"
	"image"
	"os"
	"sync/atomic"
)

var (
	snapEnabled  atomic.Bool
	editors      [2]*widget.Editor
	pointerTag   int
	focusNext    = -1
	dialog       string
	acceptDialog func()
)

func field(i int) string {
	if editors[i] == nil {
		return ""
	}
	return editors[i].Text()
}
func fields(n int) {
	hits = nil
	hot, pressed = rect{}, rect{}
	dialog = ""
	acceptDialog = nil
	resetHistoryScroll()
	focusNext = -1
	for i := range editors {
		editors[i] = nil
		if i < n {
			editors[i] = &widget.Editor{SingleLine: true, Submit: true, Mask: '•', MaxLen: 16384}
			focusNext = 0
		}
	}
	if page == home {
		syncLayout()
	}
	refreshView()
}
func inputBox(i int) {
	ed := editors[i]
	if ed == nil {
		return
	}
	y, w := inputLayout(i)
	c := edge
	if gtx.Focused(ed) {
		c = mint
	}
	box(16, float32(y), float32(w), 34, 6, c)
	box(17, float32(y+1), float32(w-2), 32, 5, 0x1d202c)
	actionArea(16, float32(y), float32(w), 34, func() { focusNext = i })
	ctx := gtx
	ctx.Constraints = layout.Exact(image.Pt(w-20, 22))
	defer op.Offset(image.Pt(26, y+6)).Push(ctx.Ops).Pop()
	style := material.Editor(linuxTheme, ed, "")
	style.TextSize = 15
	style.Layout(ctx)
}
func windowBar() {
	box(0, 0, width, barHeight, 0, 0x151722)
	box(0, barHeight-1, width, 1, 0, 0x2a2d3c)
	logo(9, 9)
	label(39, 0, 70, barHeight, 12, true, 0, white, "Usage View")
	end := 176
	if x11Supported() {
		end = 108
		windowToggle(108, "항상 위에 표시", "pin", prefs.AlwaysOnTop, toggleTopmost)
		windowToggle(142, "화면 가장자리에 붙이기", "magnet", prefs.Snap, toggleSnap)
	}
	area := clip.Rect(image.Rect(0, 0, end, barHeight)).Push(gtx.Ops)
	system.ActionInputOp(system.ActionMove).Add(gtx.Ops)
	area.Pop()
	if page == home {
		iconButton(176, 3, 34, "새로 고침", "\ue72c", mint, false, poll)
		iconButton(210, 3, 34, "잠금", "\ue72e", 0xc8bcff, false, showLock)
	}
	tool(width-72, 0, 36, barHeight-1, "최소화", "\ue921", minimizeWindow)
	tool(width-36, 0, 36, barHeight-1, "닫기", "\ue8bb", func() {
		if trayAvailable {
			minimizeWindow()
		} else {
			quit()
		}
	})
}
func captureScroll(_ uintptr) {}
func releaseScroll()          {}
func alert(text string) {
	fmt.Fprintln(os.Stderr, text)
	confirm(text, nil)
}
func confirm(text string, yes func()) {
	dialog = text
	acceptDialog = yes
	hits = nil
	hot, pressed = rect{}, rect{}
	refreshView()
}
func answer(ok bool) {
	yes := acceptDialog
	dialog = ""
	acceptDialog = nil
	hits = nil
	if ok && yes != nil {
		yes()
	}
	refreshView()
}
func drawDialog() {
	hits = nil
	hintText = ""
	box(0, 0, width, float32(height), 0, base)
	windowBar()
	label(16, 48, 286, 30, 16, true, 0, white, "Usage View")
	wrappedText(88, (height-155)/18, white, dialog)
	y := float32(height - 58)
	if acceptDialog != nil {
		iconButton(211, y, 42, "취소", "\ue711", rose, false, func() { answer(false) })
	}
	iconButton(259, y, 42, "확인", "\ue73e", mint, true, func() { answer(true) })
	drawHint()
}
func handlePointer(e pointer.Event) {
	x, y := e.Position.X, e.Position.Y
	if e.Kind == pointer.Cancel || e.Kind == pointer.Leave {
		setHot(rect{})
		if e.Kind == pointer.Cancel {
			cancelScrollDrag()
			pressed = rect{}
		}
		return
	}
	if e.Kind == pointer.Scroll {
		if dialog == "" {
			switch page {
			case home:
				scrollDashboard(int(e.Scroll.Y))
			case records:
				if e.Scroll.Y > 0 {
					scrollHistory(1)
				} else if e.Scroll.Y < 0 {
					scrollHistory(-1)
				}
			}
		}
		return
	}
	if e.Kind == pointer.Press && !e.Buttons.Contain(pointer.ButtonPrimary) {
		return
	}
	msg := uintptr(0x200)
	switch e.Kind {
	case pointer.Press:
		msg = 0x201
	case pointer.Release:
		msg = 0x202
	}
	if dialog == "" && ((page == records && historyPointer(0, msg, x, y)) || (page == home && dashboardPointer(0, msg, x, y))) {
		return
	}
	b := buttonAt(x, y)
	var r rect
	if b != nil {
		r = b.rect
	}
	setHot(r)
	switch e.Kind {
	case pointer.Press:
		pressed = r
	case pointer.Release:
		fire := b != nil && r == pressed
		pressed = rect{}
		if fire {
			b.action()
		}
	}
}
func inputEvents() {
	for {
		ev, ok := gtx.Event(pointer.Filter{Target: &pointerTag, Kinds: pointer.Press | pointer.Release | pointer.Move | pointer.Drag | pointer.Leave | pointer.Cancel | pointer.Scroll, ScrollY: pointer.ScrollRange{Min: -10000, Max: 10000}},
			key.Filter{Name: key.NameEscape}, key.Filter{Name: key.NameTab, Optional: key.ModShift})
		if !ok {
			break
		}
		switch e := ev.(type) {
		case pointer.Event:
			handlePointer(e)
		case key.Event:
			if e.State != key.Press {
				continue
			}
			if e.Name == key.NameEscape {
				if dialog != "" {
					answer(false)
				} else {
					back()
				}
			} else if editors[1] != nil {
				focusNext = 0
				if gtx.Focused(editors[0]) {
					focusNext = 1
				}
			}
		}
	}
	if dialog != "" {
		return
	}
	for _, ed := range editors {
		if ed == nil {
			continue
		}
		for {
			ev, ok := ed.Update(gtx)
			if !ok {
				break
			}
			if _, ok := ev.(widget.SubmitEvent); ok {
				submit()
				return
			}
		}
	}
}
func frameLinux(e app.FrameEvent, ops *op.Ops) {
	gtx = app.NewContext(ops, e)
	if e.Metric.PxPerDp > 0 && density != e.Metric.PxPerDp {
		density = e.Metric.PxPerDp
		syncLayout()
	}
	size := gtx.Constraints.Max
	scale := min(float32(size.X)/width, float32(size.Y)/float32(height))
	if scale <= 0 {
		e.Frame(ops)
		return
	}
	gtx.Metric = unit.Metric{PxPerDp: 1, PxPerSp: 1}
	inputEvents()
	transform := op.Affine(f32.Affine2D{}.Scale(f32.Point{}, f32.Pt(scale, scale))).Push(ops)
	event.Op(ops, &pointerTag)
	if dialog != "" {
		drawDialog()
	} else {
		drawUI()
		if focusNext >= 0 && editors[focusNext] != nil {
			gtx.Execute(key.FocusCmd{Tag: editors[focusNext]})
			focusNext = -1
		}
	}
	if hot != (rect{}) {
		pointer.CursorPointer.Add(ops)
	}
	transform.Pop()
	e.Frame(ops)
}
