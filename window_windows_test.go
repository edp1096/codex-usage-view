package main

import (
	"context"
	"encoding/base64"
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"testing"
	"time"
	"unsafe"
	"usageview/internal/provider"
)

func TestWindow(t *testing.T) {
	runtime.LockOSThread()
	t.Setenv("CODEX_HOME", t.TempDir())
	dir = t.TempDir()
	launch(func() {
		defer shutdown()
		if edit[0] == 0 || edit[1] == 0 || icon == 0 {
			t.Fatal("missing native controls")
		}
		paint()
		testWindowBar(t)
		if path := os.Getenv("CUV_LOCK_PREVIEW"); path != "" {
			renderPreview(t, path)
		}
		for _, h := range edit {
			api("SetWindowTextW", h, uintptr(unsafe.Pointer(u("1"))))
		}
		submit()
		if page != home || session == nil || db == nil {
			t.Fatalf("open failed %s %s", note, warning)
		}
		paint()
		testServiceLayouts(t)
		testPanelShortcuts(t)
		paint()
		testWindowToggles(t)
		setup(0)
		paint()
		testWindowBar(t)
		if path := os.Getenv("CUV_SETTINGS_PREVIEW"); path != "" {
			renderPreview(t, path)
		}
		back()
		testPolling(t)
		testCodexSync(t)
		for i := range states {
			session.Keys[i] = "dummy"
			states[i] = status{sample: sample{At: time.Now(), Report: provider.Report{Plan: "Demo", Windows: []provider.Window{{Label: "5시간", Used: 30, Reset: time.Now().Add(time.Hour)}}}}}
		}
		paint()
		back()
		paint()
		preview(t)
		testCompactScreens(t)
		historyView(0)
		paint()
		testWindowBar(t)
		back()
		paint()
		testWindowBar(t)
		showLock()
		paint()
		testWindowBar(t)
		if path := os.Getenv("CUV_UNLOCK_PREVIEW"); path != "" {
			renderPreview(t, path)
		}
		if session != nil || db != nil || field(0) != "" || field(1) != "" {
			t.Fatal("lock failed")
		}
		api("SetWindowTextW", edit[0], uintptr(unsafe.Pointer(u("1"))))
		submit()
		if page != home {
			t.Fatalf("unlock failed %s", note)
		}
	})
}

func testWindowToggles(t *testing.T) {

	for _, on := range []bool{true, false} {
		for _, x := range []int{125, 159} {
			pos := px(x) | px(20)<<16
			windowProc(hwnd, 0x201, 1, pos)
			windowProc(hwnd, 0x202, 0, pos)
		}
		if prefs != (windowPrefs{AlwaysOnTop: on, Snap: on, Height: height}) || prefs != loadWindowPrefs() {
			t.Fatalf("window toggle state %+v", prefs)
		}

		if top := api("GetWindowLongW", hwnd, ^uintptr(19))&8 != 0; top != on {
			t.Fatalf("WS_EX_TOPMOST = %v, expected %v", top, on)
		}
		setHot(rect{})
		paint()
	}
}
func testWindowBar(t *testing.T) {
	t.Helper()
	if width != 318 || height < minHeight {
		t.Fatalf("unexpected width %d for page %d", width, page)
	}
	checkControlBounds(t)
	checkEditAlignment(t)
	var outer, client bounds
	api("GetWindowRect", hwnd, uintptr(unsafe.Pointer(&outer)))
	api("GetClientRect", hwnd, uintptr(unsafe.Pointer(&client)))
	if outer.r-outer.l != client.r || outer.b-outer.t != client.b || client.r != int32(px(width)) || client.b != int32(px(height)) {
		t.Fatalf("unexpected nonclient area: outer=%+v client=%+v", outer, client)
	}
	hitTest := func(x, y int) uintptr {
		p := point{int32(px(x)), int32(px(y))}
		api("ClientToScreen", hwnd, uintptr(unsafe.Pointer(&p)))
		return api("SendMessageW", hwnd, 0x84, 0, uintptr(uint16(p.x))|uintptr(uint16(p.y))<<16)
	}
	for _, p := range []struct {
		x, y int
		want uintptr
	}{{24, 20, 2}, {94, 20, 2}, {125, 20, 1}, {159, 20, 1}, {width - 54, 20, 1}, {width - 17, 20, 1}, {80, 87, 1}} {
		if got := hitTest(p.x, p.y); got != p.want {
			t.Fatalf("page %d, (%d,%d) hit %d, expected %d", page, p.x, p.y, got, p.want)
		}
	}
	if page == home {
		if hitTest(193, 20) != 1 || hitTest(227, 20) != 1 {
			t.Fatal("toolbar controls must not drag window")
		}
		windowProc(hwnd, 0x201, 0, px(227)|px(20)<<16)
		windowProc(hwnd, 0x202, 0, px(200)|px(24)<<16)
		setHot(rect{})
		if page != home || pressed != (rect{}) {
			t.Fatal("dragging away should cancel lock button")
		}
	}
}

func checkControlBounds(t *testing.T) {
	t.Helper()
	for i, h := range hits {
		if h.l < 0 || h.t < 0 || h.r > float32(width) || h.b > float32(height) {
			t.Fatalf("page %d: control outside window %+v", page, h.rect)
		}
		for _, other := range hits[:i] {
			if h.l < other.r && other.l < h.r && h.t < other.b && other.t < h.b {
				t.Fatalf("page %d: overlapping controls %+v and %+v", page, h.rect, other.rect)
			}
		}
	}
}

func testPanelShortcuts(t *testing.T) {
	t.Helper()
	original, keys, before := openPage, session.Keys, states
	defer setHot(rect{})
	defer func() { openPage, session.Keys, states = original, keys, before; back() }()
	var opened string
	openPage = func(url string) { opened = url }
	for _, mode := range []string{"connected", "loading", "error"} {
		for i := range states {
			session.Keys[i] = "test"
			states[i] = status{busy: mode == "loading"}
			if mode == "error" {
				states[i].problem = "test failure"
			}
		}
		back()
		paint()
		testWindowBar(t)
		for _, link := range []struct {
			x, y float32
			url  string
		}{
			{187, 66, "https://platform.openai.com/settings/organization/billing/credit-grants"},
			{221, 66, "https://chatgpt.com/codex/settings/usage"},
			{221, 202, "https://opencode.ai/console"},
			{221, 370, "https://commandcode.ai/usage"},
		} {
			opened = ""
			dashboardScroll = min(dashboardMaxScroll(), max(0, int(link.y)-height+64))
			link.y -= float32(dashboardScroll)
			paint()
			windowProc(hwnd, 0x200, 0, px(int(link.x))|px(int(link.y))<<16)
			paint()
			want := "웹에서 사용량 확인"
			if link.x == 187 {
				want = "API 잔액"
			}
			if hintText != want {
				t.Fatalf("%s: expected tooltip %q, got %q", mode, want, hintText)
			}
			windowProc(hwnd, 0x201, 0, px(int(link.x))|px(int(link.y))<<16)
			windowProc(hwnd, 0x202, 0, px(int(link.x))|px(int(link.y))<<16)
			if opened != link.url {
				t.Fatalf("%s: expected %s, opened %s", mode, link.url, opened)
			}
		}
		for _, h := range hits {
			if h.l <= 94 && h.r >= 94 && h.t <= 34 && h.b >= 34 {
				t.Fatal("API shortcut still in app header")
			}
		}
	}
}

func testCodexSync(t *testing.T) {
	if unsafe.Sizeof(fileDialog{}) != 152 {
		t.Fatal("OPENFILENAMEW layout")
	}
	old := fetch[0]
	defer func() { fetch[0] = old }()
	sampleToken := func(id, sig string) string {
		return "h." + base64.RawURLEncoding.EncodeToString([]byte(`{"sub":"person","chatgpt_account_id":"`+id+`"}`)) + "." + sig
	}
	prior := sampleToken("ac1", "old")
	fresh := sampleToken("ac1", "new")
	session.Keys[0] = prior
	firstID, _ := historyAccount(session, 0)
	codexSource = filepath.Join(t.TempDir(), "auth.json")
	for _, tc := range []struct {
		source, want, stored string
		fail                 bool
	}{
		{sampleToken("ac2", "other"), prior, prior, false},
		{fresh, fresh, prior, true},
		{fresh, fresh, fresh, false},
	} {
		if err := os.WriteFile(codexSource, []byte(`{"tokens":{"access_token":"`+tc.source+`"}}`), 0600); err != nil {
			t.Fatal(err)
		}
		seen := make(chan string, 1)
		fetch[0] = func(ctx context.Context, s string) (provider.Report, error) {
			seen <- s
			if tc.fail {
				return provider.Report{}, errors.New("denied")
			}
			return provider.Report{Plan: "test"}, nil
		}
		startPoll(0)
		deadline := time.Now().Add(2 * time.Second)
		for states[0].busy {
			if time.Now().After(deadline) {
				t.Fatal("sync timed out")
			}
			time.Sleep(time.Millisecond)
			receive()
		}
		if <-seen != tc.want || session.Keys[0] != tc.stored {
			t.Fatal("unexpected account or replacement")
		}
	}
	showLock()
	if codexSource != "" {
		t.Fatal("file binding survived lock")
	}
	api("SetWindowTextW", edit[0], uintptr(unsafe.Pointer(u("1"))))
	submit()
	if session == nil || session.Keys[0] != fresh {
		t.Fatal("updated token not persisted")
	}
	if id, err := historyAccount(session, 0); err != nil || id != firstID {
		t.Fatal("token rotation broke history")
	}
	for states[0].busy {
		time.Sleep(time.Millisecond)
		receive()
	}
}

func testPolling(t *testing.T) {
	old := fetch
	defer func() { fetch = old }()
	started := make(chan int, 3)
	allow := make(chan struct{})
	for i := range fetch {
		session.Keys[i] = "offline-test"
		fetch[i] = func(ctx context.Context, key string) (provider.Report, error) {
			started <- i
			<-allow
			if i == 1 {
				return provider.Report{}, errors.New("test error")
			}
			return provider.Report{Plan: "Demo"}, nil
		}
	}
	poll()
	for range 3 {
		select {
		case <-started:
		case <-time.After(time.Second):
			t.Fatal("providers did not launch concurrently")
		}
	}
	prev := ticket
	poll()
	if ticket != prev {
		t.Fatal("overlapping refresh")
	}
	close(allow)
	deadline := time.Now().Add(2 * time.Second)
	for states[0].busy || states[1].busy || states[2].busy {
		if time.Now().After(deadline) {
			t.Fatal("poll stalled")
		}
		time.Sleep(time.Millisecond)
		receive()
	}
	if states[1].problem == "" || states[0].Report.Plan != "Demo" || states[2].Report.Plan != "Demo" {
		t.Fatal("failure isolation")
	}
	showLock()
	results <- result{ticket: prev, index: 0, report: provider.Report{Plan: "stale"}}
	receive()
	if states[0].Report.Plan != "" {
		t.Fatal("locked app accepted a stale reply")
	}
	api("SetWindowTextW", edit[0], uintptr(unsafe.Pointer(u("1"))))
	submit()
	if session == nil || page != home {
		t.Fatal("reopen failed")
	}
}
