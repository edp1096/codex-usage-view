package main

import (
	"os"
	"path/filepath"
	"testing"
	"time"
	"unsafe"

	"usageview/internal/provider"
)

func checkEditAlignment(t *testing.T) {
	t.Helper()
	want := 0
	if page == settings || page == locked {
		want = 1
		if page == locked && creating {
			want = 2
		}
	}
	// The two password boxes are painted in reverse order. Match the native
	// controls to the actual I-beam hit areas from top to bottom.
	var boxes []rect
	for _, h := range hits {
		if h.cursor == 32513 {
			boxes = append(boxes, h.rect)
		}
	}
	if len(boxes) != want {
		t.Fatalf("page %d slot %d: %d input boxes, want %d", page, slot, len(boxes), want)
	}
	if want == 2 && boxes[0].t > boxes[1].t {
		boxes[0], boxes[1] = boxes[1], boxes[0]
	}
	for i, h := range edit {
		// The offscreen test parent is hidden, so check the child's own WS_VISIBLE.
		visible := api("GetWindowLongW", h, ^uintptr(15))&0x10000000 != 0
		if visible != (i < want) {
			t.Fatalf("page %d slot %d: edit %d visible=%v", page, slot, i, visible)
		}
		if !visible {
			continue
		}
		var r bounds
		if api("GetWindowRect", h, uintptr(unsafe.Pointer(&r))) == 0 {
			t.Fatalf("cannot measure edit %d", i)
		}
		a, b := point{r.l, r.t}, point{r.r, r.b}
		for _, p := range []*point{&a, &b} {
			if api("ScreenToClient", hwnd, uintptr(unsafe.Pointer(p))) == 0 {
				t.Fatalf("cannot convert edit %d to client coordinates", i)
			}
		}
		box := boxes[i]
		// Position and extent round separately at fractional DPI.
		if a.x >= b.x || a.y >= b.y || a.x < int32(px(int(box.l)))-1 ||
			a.y < int32(px(int(box.t)))-1 || b.x > int32(px(int(box.r)))+1 ||
			b.y > int32(px(int(box.b)))+1 {
			t.Fatalf("page %d slot %d: edit %d (%+v to %+v) outside %+v at scale %.2f", page, slot, i, a, b, box, scale)
		}
	}
}

func testCompactScreens(t *testing.T) {
	t.Helper()
	oldSlot, oldOffset, oldSamples, oldNote := slot, offset, samples, note
	oldAvailable, oldLocal := availableLogin, hasLocalAuth
	oldBusy, oldLoginNote := loginBusy, loginNote
	defer func() {
		back()
		slot, offset, samples, note = oldSlot, oldOffset, oldSamples, oldNote
		availableLogin, hasLocalAuth = oldAvailable, oldLocal
		loginBusy, loginNote = oldBusy, oldLoginNote
		paint()
	}()
	expectedHeight := height
	out := os.Getenv("CUV_COMPACT_DIR")
	if out != "" {
		if err := os.MkdirAll(out, 0700); err != nil {
			t.Fatal(err)
		}
	}
	screen := func(name string) {
		t.Helper()
		if width != 318 || height != expectedHeight {
			t.Fatalf("%s: unexpected window size %dx%d", name, width, height)
		}
		paint()
		testWindowBar(t)
		if out != "" {
			renderPreview(t, filepath.Join(out, name+".png"))
		}
	}
	for i, name := range []string{"chatgpt", "opencode", "commandcode"} {
		setup(i)
		availableLogin, hasLocalAuth = true, true
		screen(name)
		if i == 0 {
			availableLogin, hasLocalAuth = false, false
			screen("chatgpt-manual")
		}
		back()
	}

	page, slot = signingIn, 0
	availableLogin, loginBusy, loginNote = true, true, "브라우저에서 로그인을 완료하세요."
	fields(0)
	screen("login-busy")
	loginBusy, loginNote = false, "로그인 시간이 만료되었습니다. 다시 로그인해 주세요."
	screen("login-failure")
	back()

	page, slot, offset, samples = records, 1, 0, nil
	fields(0)
	screen("history-empty")
	now := time.Now()
	for i := range 21 {
		samples = append(samples, sample{
			At: now.Add(-time.Duration(i) * 5 * time.Minute),
			Report: provider.Report{Windows: []provider.Window{
				{Label: "5시간", Used: float64(20 - i)},
				{Label: "주간", Used: float64(50 - i)},
				{Label: "월간", Used: float64(100 - i)},
			}},
		})
	}
	fields(0)
	screen("history")
	wheel := func(delta int16, want int) {
		t.Helper()
		windowProc(hwnd, 0x20a, uintptr(uint16(delta))<<16, 0)
		if offset != want {
			t.Fatalf("wheel %d: offset %d, want %d", delta, offset, want)
		}
	}
	drag := func(from, to, want int) {
		t.Helper()
		at := func(y int) uintptr { return px(304) | px(y)<<16 }
		windowProc(hwnd, 0x201, 1, at(from))
		windowProc(hwnd, 0x200, 1, at(to))
		windowProc(hwnd, 0x202, 0, at(to))
		if offset != want {
			t.Fatalf("drag from %d to %d: offset %d, want %d", from, to, offset, want)
		}
	}
	wheel(120, 0)
	wheel(-120, 3)
	wheel(-120, 6)
	screen("history-middle")
	wheel(120, 3)
	wheel(120, 0)
	paint()
	bottom := height - 53
	last := historyTrack().limit
	drag(120, bottom, last)
	wheel(-120, last)
	screen("history-end")
	drag(bottom-12, 105, 0)
	wheel(120, 0)
	for len(samples) < 50 {
		samples = append(samples, samples[0])
	}
	last = historyTrack().limit
	drag(120, bottom, last)
	wheel(-120, last)
	screen("history-50")
	drag(bottom-12, 105, 0)
	wheel(-60, 0)
	wheel(-60, 3)
	wheel(120, 0)
}
