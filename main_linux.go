package main

import (
	"fmt"
	"gioui.org/app"
	"gioui.org/io/system"
	"gioui.org/op"
	"gioui.org/unit"
	"golang.org/x/sys/unix"
	"os"
	"path/filepath"
	"time"
)

var (
	dir                    string
	prefs                  windowPrefs
	win                    app.Window
	trayAvailable, exiting bool
	events                         = make(chan func(), 64)
	stopped                        = make(chan struct{})
	density                float32 = 1
)

func acquireLock(root string) (*os.File, error) {
	f, err := os.OpenFile(filepath.Join(root, "usage.lock"), os.O_CREATE|os.O_RDWR|unix.O_NOFOLLOW, 0600)
	if err != nil {
		return nil, err
	}
	if err = unix.Flock(int(f.Fd()), unix.LOCK_EX|unix.LOCK_NB); err != nil {
		f.Close()
		return nil, err
	}
	return f, nil
}
func main() {
	go func() {
		if err := runLinux(); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		os.Exit(0)
	}()
	app.Main()
}
func runLinux() error {
	path, err := os.Executable()
	if err != nil {
		return err
	}
	dir = filepath.Join(filepath.Dir(path), "data")
	if err = os.MkdirAll(dir, 0700); err != nil {
		return err
	}
	lock, err := acquireLock(dir)
	if err != nil {
		return fmt.Errorf("Usage View 실행 중 또는 데이터 폴더 접근 불가: %w", err)
	}
	defer lock.Close()
	prefs = loadWindowPrefs()
	height = requestedHeight()
	win.Option(app.Title("Usage View"), app.Decorated(false))
	windowSize()
	showLock()
	trayAvailable = startTray()
	defer func() {
		close(stopped)
		stopTray()
		closeX11()
		shutdown()
		loginWorkers.Wait()
		warnCleanup()
	}()
	var ops op.Ops
	go clockLoop()
	for {
		e := win.Event()
		for len(events) > 0 {
			(<-events)()
		}
		switch e := e.(type) {
		case app.X11ViewEvent:
			initX11(e.Window)
			if e.Valid() {
				x11SetTop(prefs.AlwaysOnTop)
				syncLayout()
			}
		case app.WaylandViewEvent:
			closeX11()
		case *app.ClosingEvent:
			if !exiting && trayAvailable {
				e.Abort()
				minimizeWindow()
			}
		case app.DestroyEvent:
			return e.Err
		case app.FrameEvent:
			frameLinux(e, &ops)
		}
	}
}
func clockLoop() {
	ticker := time.NewTicker(150 * time.Millisecond)
	defer ticker.Stop()
	last := time.Now()
	for {
		select {
		case <-stopped:
			return
		case now := <-ticker.C:
			if now.Sub(last) >= time.Second {
				last = now
				postUI(func() {
					if session != nil && time.Now().After(next) {
						poll()
						refreshView()
					}
					if page == home && time.Now().Unix()%15 == 0 {
						refreshView()
					}
				})
			}
			if snapEnabled.Load() {
				postUI(x11Snap)
			}
		}
	}
}
func postUI(f func()) {
	select {
	case <-stopped:
		return
	case events <- f:
		win.Invalidate()
	}
}
func pollNotifier() func() { return func() { postUI(receive) } }
func signalLogin()         { postUI(receiveLogin) }
func refreshView()         { win.Invalidate() }
func windowSize() {
	h := unit.Dp(height)
	win.Option(app.MinSize(width, h), app.MaxSize(width, h), app.Size(width, h))
}
func syncLayout() {
	target := requestedHeight()
	if work := x11WorkHeight(); work > 0 {
		target = fitHeight(target, work, uintptr(96*density))
	}
	if target != height {
		height = target
		windowSize()
	}
	dashboardScroll = min(dashboardScroll, dashboardMaxScroll())
	rememberHeight()
	snapEnabled.Store(x11Supported() && prefs.Snap)
}
func minimizeWindow() { win.Perform(system.ActionMinimize) }
func showLinuxWindow() {
	win.Option(app.Windowed.Option())
	win.Perform(system.ActionRaise)
	x11Raise()
	refreshView()
}
func quit() { exiting = true; win.Perform(system.ActionClose) }
func storeWindowPrefs() {
	if saveWindowPrefs(prefs) != nil {
		alert("창 설정을 저장할 수 없습니다.")
	}
	refreshView()
}
func toggleTopmost() {
	prefs.AlwaysOnTop = !prefs.AlwaysOnTop
	x11SetTop(prefs.AlwaysOnTop)
	storeWindowPrefs()
}
func toggleSnap() { prefs.Snap = !prefs.Snap; snapEnabled.Store(prefs.Snap); storeWindowPrefs() }
