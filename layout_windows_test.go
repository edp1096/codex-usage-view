package main

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"testing"
	"time"
)

func TestRestoreWindowHeight(t *testing.T) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	dir = t.TempDir()
	t.Setenv("CODEX_HOME", t.TempDir())
	if err := saveWindowPrefs(windowPrefs{Height: 398, Snap: true}); err != nil {
		t.Fatal(err)
	}
	launch(func() {
		defer shutdown()
		work := monitorWork(nil)
		want := fitHeight(398, int(work.b-work.t), api("GetDpiForWindow", hwnd))
		if page != locked || height != want || !prefs.Snap {
			t.Fatalf("restored %d, want %d", height, want)
		}
		paint()
		testWindowBar(t)
	})
}

func TestLayoutLimits(t *testing.T) {
	for _, c := range []struct {
		work int
		dpi  uintptr
		want int
	}{{1080, 96, 566}, {600, 96, 510}, {800, 144, 453}, {320, 144, 320}} {
		if got := fitHeight(566, c.work, c.dpi); got != c.want {
			t.Fatalf("limit %v got %d", c, got)
		}
	}
}

func testServiceLayouts(t *testing.T) {
	oldKeys, oldStates := session.Keys, states
	defer func() { session.Keys, states = oldKeys, oldStates; back(); paint() }()
	out := os.Getenv("CUV_COMPACT_DIR")
	if out != "" {
		if err := os.MkdirAll(out, 0700); err != nil {
			t.Fatal(err)
		}
	}
	screen := func(name string) {
		paint()
		testWindowBar(t)
		setHot(rect{})
		if out != "" {
			renderPreview(t, filepath.Join(out, name+".png"))
		}
	}
	for mask, want := range []int{320, 320, 320, 382, 320, 398, 430, 566} {
		for i := range states {
			session.Keys[i] = ""
			if mask&(1<<i) != 0 {
				session.Keys[i] = "test"
			}
		}
		sampleUsage()
		back()
		initial := height
		if requestedHeight() != want || height > want || loadWindowPrefs().Height != height {
			t.Fatalf("mask %d got %d (%d), want %d", mask, height, requestedHeight(), want)
		}
		screen(fmt.Sprintf("services-%d", mask))
		var missing []int
		for i, k := range session.Keys {
			if k == "" {
				missing = append(missing, i)
			}
		}
		add := buttonAt(254, float32(height-20))
		if mask == 0 {
			add = buttonAt(159, float32(height/2-38))
		}
		if (add != nil) != (len(missing) > 0) {
			t.Fatalf("mask %d: add button", mask)
		}
		if add != nil {
			add.action()
			screen(fmt.Sprintf("picker-%d", mask))
			for row, i := range missing {
				b := buttonAt(66, float32(130+68*row))
				if b == nil {
					t.Fatalf("missing picker item %d", i)
				}
				b.action()
				if page != settings || slot != i {
					t.Fatalf("expected setup %d", i)
				}
				paint()
				testWindowBar(t)
				openAddService()
				paint()
			}
			back()
		}
		for i := range states {
			setup(i)
			paint()
			testWindowBar(t)
			if height != initial {
				t.Fatal("settings resized")
			}
			if mask == 0 {
				screen(fmt.Sprintf("small-settings-%d", i))
			}
			back()
		}
		page = records
		offset = 0
		samples = make([]sample, 50)
		for i := range samples {
			samples[i].At = time.Now()
		}
		fields(0)
		scrollHistory(100)
		paint()
		testWindowBar(t)
		if offset+historyTrack().visible != 50 || height != initial {
			t.Fatal("history layout")
		}
		back()
	}
	// Constrain the work area on the hidden test window to exercise clipping
	// even when the host monitor can fit all three cards.
	work := monitorWork(nil)
	work.b = work.t + 370
	fitWindow(nil, 96, work)
	if height != 320 || dashboardMaxScroll() != 246 {
		t.Fatal("dashboard height cap")
	}
	screen("clipped-top")
	if buttonAt(221, 370) != nil {
		t.Fatal("offscreen shortcut is clickable")
	}
	down := int16(-120)
	windowProc(hwnd, 0x20a, uintptr(uint16(down))<<16, 0)
	if dashboardScroll != 60 {
		t.Fatal("dashboard wheel")
	}
	screen("clipped-middle")
	if b := buttonAt(221, 12); b == nil || b.t != 3 || b.b != 37 {
		t.Fatal("card shortcut in title bar")
	}
	at := func(y int) uintptr { return px(313) | px(y)<<16 }
	windowProc(hwnd, 0x201, 1, at(90))
	windowProc(hwnd, 0x200, 1, at(279))
	windowProc(hwnd, 0x202, 0, at(279))
	if dashboardScroll != 246 {
		t.Fatalf("scroll drag %d", dashboardScroll)
	}
	screen("clipped-bottom")
	if buttonAt(221, 124) == nil {
		t.Fatal("last shortcut not visible")
	}
	sizeWindow(nil, api("GetDpiForWindow", hwnd))
}
