package main

import (
	"context"
	"fmt"
	"os"
	"time"

	"github.com/godbus/dbus/v5"
	"github.com/godbus/dbus/v5/introspect"
	"github.com/godbus/dbus/v5/prop"
)

const (
	trayWatcher                  = "org.kde.StatusNotifierWatcher"
	trayItemIF                   = "org.kde.StatusNotifierItem"
	trayMenuIF                   = "com.canonical.dbusmenu"
	trayItemPath dbus.ObjectPath = "/StatusNotifierItem"
	trayMenuPath dbus.ObjectPath = "/Menu"
)

var trayBus *dbus.Conn // owned by the UI thread
var trayStopped chan struct{}

// StatusNotifierItem expects network byte order ARGB, without PNG headers.
type trayPixmap struct {
	Width, Height int32
	Pixels        []byte
}

func trayPixmaps() []trayPixmap {
	var images []trayPixmap
	for _, size := range []int{16, 22, 24, 32, 48, 64} {
		pixels := make([]byte, 4*size*size)
		for j := range size {
			for i := range size {
				x, y := (i*32+16)/size, (j*32+16)/size
				dx, dy := max(0, 6-x, x-25), max(0, 6-y, y-25)
				if dx*dx+dy*dy > 40 {
					continue
				}
				color := [4]byte{255, 13, 20, 31}
				if x >= 5 && x <= 26 && y >= 5 && y < 27 && (x-5)%8 < 6 && y >= 17-(x-5)/8*6 {
					color = [4]byte{255, 104, 228, 193}
				}
				copy(pixels[4*(j*size+i):], color[:])
			}
		}
		images = append(images, trayPixmap{int32(size), int32(size), pixels})
	}
	return images
}

type trayItem struct{}

func (trayItem) Activate(x, y int32) *dbus.Error                    { postUI(showLinuxWindow); return nil }
func (t trayItem) SecondaryActivate(x, y int32) *dbus.Error         { return t.Activate(x, y) }
func (t trayItem) ContextMenu(x, y int32) *dbus.Error               { return t.Activate(x, y) }
func (trayItem) Scroll(delta int32, orientation string) *dbus.Error { return nil }

type trayMenu struct{}
type trayEntry struct {
	ID         int32
	Properties map[string]dbus.Variant
}
type trayLayout struct {
	ID         int32
	Properties map[string]dbus.Variant
	Children   []dbus.Variant
}
type trayEvent struct {
	ID        int32
	Name      string
	Data      dbus.Variant
	Timestamp uint32
}

var trayLabels = [...]string{"", "창 열기", "잠금", "종료"}

func trayProperties(id int32, names []string) map[string]dbus.Variant {
	if id < 0 || int(id) >= len(trayLabels) {
		return nil
	}
	props := map[string]dbus.Variant{}
	if id == 0 {
		props["children-display"] = dbus.MakeVariant("submenu")
	} else {
		props["label"] = dbus.MakeVariant(trayLabels[id])
		props["enabled"] = dbus.MakeVariant(true)
		props["visible"] = dbus.MakeVariant(true)
	}
	if len(names) == 0 {
		return props
	}
	selected := map[string]dbus.Variant{}
	for _, name := range names {
		if v, ok := props[name]; ok {
			selected[name] = v
		}
	}
	return selected
}

func (trayMenu) GetLayout(parent, depth int32, names []string) (uint32, trayLayout, *dbus.Error) {
	root := trayLayout{ID: parent, Properties: trayProperties(parent, names)}
	if root.Properties == nil {
		return 0, root, dbus.MakeFailedError(fmt.Errorf("unknown menu item"))
	}
	if parent == 0 && depth != 0 {
		for id := int32(1); int(id) < len(trayLabels); id++ {
			root.Children = append(root.Children, dbus.MakeVariant(trayLayout{ID: id, Properties: trayProperties(id, names)}))
		}
	}
	return 1, root, nil
}

func (trayMenu) GetGroupProperties(ids []int32, names []string) ([]trayEntry, *dbus.Error) {
	if len(ids) == 0 {
		ids = []int32{0, 1, 2, 3}
	}
	var result []trayEntry
	for _, id := range ids {
		if props := trayProperties(id, names); props != nil {
			result = append(result, trayEntry{id, props})
		}
	}
	return result, nil
}

func (trayMenu) GetProperty(id int32, name string) (dbus.Variant, *dbus.Error) {
	v, ok := trayProperties(id, nil)[name]
	if !ok {
		return dbus.Variant{}, dbus.MakeFailedError(fmt.Errorf("unknown menu property"))
	}
	return v, nil
}

func (trayMenu) Event(id int32, name string, data dbus.Variant, stamp uint32) *dbus.Error {
	if name != "clicked" {
		return nil
	}
	switch id {
	case 1:
		postUI(showLinuxWindow)
	case 2:
		postUI(func() { showLock(); showLinuxWindow() })
	case 3:
		postUI(quit)
	default:
		return dbus.MakeFailedError(fmt.Errorf("unknown menu item"))
	}
	return nil
}

func (m trayMenu) EventGroup(events []trayEvent) ([]int32, *dbus.Error) {
	var failed []int32
	for _, e := range events {
		if m.Event(e.ID, e.Name, e.Data, e.Timestamp) != nil {
			failed = append(failed, e.ID)
		}
	}
	return failed, nil
}
func (trayMenu) AboutToShow(id int32) (bool, *dbus.Error)                     { return false, nil }
func (trayMenu) AboutToShowGroup(ids []int32) ([]int32, []int32, *dbus.Error) { return nil, nil, nil }

func exportTrayObject(c *dbus.Conn, path dbus.ObjectPath, iface string, object any, values map[string]*prop.Prop) error {
	if err := c.Export(object, path, iface); err != nil {
		return err
	}
	props, err := prop.Export(c, path, prop.Map{iface: values})
	if err != nil {
		return err
	}
	node := introspect.Node{Name: string(path), Interfaces: []introspect.Interface{
		prop.IntrospectData,
		{Name: iface, Methods: introspect.Methods(object), Properties: props.Introspection(iface)},
	}}
	return c.Export(introspect.NewIntrospectable(&node), path, "org.freedesktop.DBus.Introspectable")
}

func startTray() bool {
	if trayBus != nil {
		return true
	}
	c, err := dbus.ConnectSessionBus()
	if err != nil {
		return false
	}
	defer func() {
		if trayBus != c {
			c.Close()
		}
	}()
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	watcher := c.Object(trayWatcher, "/StatusNotifierWatcher")
	var host dbus.Variant
	if err := watcher.CallWithContext(ctx, "org.freedesktop.DBus.Properties.Get", dbus.FlagNoAutoStart, trayWatcher, "IsStatusNotifierHostRegistered").Store(&host); err != nil || host.Value() != true {
		return false
	}
	service := fmt.Sprintf("org.kde.StatusNotifierItem-%d-1", os.Getpid())
	reply, err := c.RequestName(service, dbus.NameFlagDoNotQueue)
	if err != nil || reply != dbus.RequestNameReplyPrimaryOwner {
		return false
	}
	if exportTrayObject(c, trayItemPath, trayItemIF, trayItem{}, map[string]*prop.Prop{
		"Category": {Value: "ApplicationStatus"}, "Id": {Value: "codex-usage-view"}, "Title": {Value: "Usage View"},
		"Status": {Value: "Active"}, "WindowId": {Value: uint32(0)}, "IconName": {Value: ""}, "IconPixmap": {Value: trayPixmaps()},
		"ItemIsMenu": {Value: false}, "Menu": {Value: trayMenuPath},
	}) != nil {
		return false
	}
	if exportTrayObject(c, trayMenuPath, trayMenuIF, trayMenu{}, map[string]*prop.Prop{
		"Version": {Value: uint32(3)}, "TextDirection": {Value: "ltr"}, "Status": {Value: "normal"}, "IconThemePath": {Value: []string{}},
	}) != nil {
		return false
	}
	signals := make(chan *dbus.Signal, 4)
	c.Signal(signals)
	if c.AddMatchSignalContext(ctx, dbus.WithMatchSender("org.freedesktop.DBus"), dbus.WithMatchInterface("org.freedesktop.DBus"), dbus.WithMatchMember("NameOwnerChanged"), dbus.WithMatchArg(0, trayWatcher)) != nil {
		return false
	}
	if c.AddMatchSignalContext(ctx, dbus.WithMatchSender(trayWatcher), dbus.WithMatchInterface(trayWatcher), dbus.WithMatchMember("StatusNotifierHostUnregistered")) != nil {
		return false
	}
	if watcher.CallWithContext(ctx, trayWatcher+".RegisterStatusNotifierItem", dbus.FlagNoAutoStart, service).Err != nil {
		return false
	}
	stopped := make(chan struct{})
	trayBus, trayStopped = c, stopped
	go func() {
		for {
			select {
			case <-stopped:
				return
			case signal := <-signals:
				if signal != nil && signal.Name != trayWatcher+".StatusNotifierHostUnregistered" &&
					(signal.Name != "org.freedesktop.DBus.NameOwnerChanged" || len(signal.Body) != 3 || signal.Body[0] != trayWatcher) {
					continue
				}
			case <-c.Context().Done():
			}
			break
		}
		select {
		case <-stopped:
			return
		default:
		}
		postUI(func() {
			if trayBus == c {
				stopTray()
				trayAvailable = false
				showLinuxWindow()
			}
		})
	}()
	return true
}

func stopTray() {
	if c := trayBus; c != nil {
		close(trayStopped)
		trayBus = nil
		c.Close()
	}
}
