package main

/*
#cgo LDFLAGS: -lX11
#include <X11/Xlib.h>
#include <X11/Xatom.h>
#include <stdint.h>
#include <stdio.h>

// Dedicated connection. No events, display handle or error handlers are
// borrowed from Gio. Each operation runs on the application's UI thread.
static Display *uvDpy;
static Window uvRoot, uvWin;
static Atom uvState, uvAbove, uvActivate, uvMove, uvDesktop, uvWork;

static void uvClose(void) {
	if (uvDpy) XCloseDisplay(uvDpy);
	uvDpy = NULL;
	uvWin = None;
}

static int uvInit(uintptr_t id) {
	uvClose();
	if (!id || !(uvDpy = XOpenDisplay(NULL))) return 0;
	uvWin = (Window)id;
	XWindowAttributes attr;
	if (!XGetWindowAttributes(uvDpy, uvWin, &attr)) {
		uvClose();
		return 0;
	}
	uvRoot = attr.root;
	uvState = XInternAtom(uvDpy, "_NET_WM_STATE", False);
	uvAbove = XInternAtom(uvDpy, "_NET_WM_STATE_ABOVE", False);
	uvActivate = XInternAtom(uvDpy, "_NET_ACTIVE_WINDOW", False);
	uvMove = XInternAtom(uvDpy, "_NET_MOVERESIZE_WINDOW", False);
	uvDesktop = XInternAtom(uvDpy, "_NET_CURRENT_DESKTOP", False);
	uvWork = XInternAtom(uvDpy, "_NET_WORKAREA", False);
	return 1;
}

static void uvSend(Atom atom, long a, long b, long c, long d) {
	XEvent msg = {0};
	msg.xclient.type = ClientMessage;
	msg.xclient.window = uvWin;
	msg.xclient.message_type = atom;
	msg.xclient.format = 32;
	msg.xclient.data.l[0] = a;
	msg.xclient.data.l[1] = b;
	msg.xclient.data.l[2] = c;
	msg.xclient.data.l[3] = d;
	XSendEvent(uvDpy, uvRoot, False, SubstructureRedirectMask | SubstructureNotifyMask, &msg);
	XFlush(uvDpy);
}

static void uvTop(int on) {
	uvSend(uvState, on, uvAbove, 0, 1);
}
static void uvRaise(void) {
	XMapRaised(uvDpy, uvWin);
	uvSend(uvActivate, 1, CurrentTime, 0, 0);
}
static void uvReposition(int x, int y) {
	// Specify only the x and y fields; leave Gio's client size untouched.
	uvSend(uvMove, StaticGravity | (3 << 8) | (1 << 12), x, y, 0);
}

typedef struct { int x,y,w,h; } uvRect;
static int uvGeometry(uvRect *r) {
	XWindowAttributes attr;
	Window child;
	if (!XGetWindowAttributes(uvDpy, uvWin, &attr)) return 0;
	r->w = attr.width;
	r->h = attr.height;
	return XTranslateCoordinates(uvDpy, uvWin, uvRoot, 0, 0, &r->x, &r->y, &child);
}

// Xlib represents even format-32 properties as arrays of native longs.
static unsigned long *uvCardinals(Atom property, long offset, long count, unsigned long *n) {
	Atom type;
	int format;
	unsigned long rest;
	unsigned char *data = NULL;
	if (property != None &&
		XGetWindowProperty(uvDpy, uvRoot, property, offset, count, False, XA_CARDINAL,
			&type, &format, n, &rest, &data) == Success && type == XA_CARDINAL && format == 32)
		return (unsigned long *)data;
	if (data) XFree(data);
	return NULL;
}

static uvRect uvWorkArea(uvRect win) {
	unsigned long n = 0;
	unsigned long *p = uvCardinals(uvDesktop, 0, 1, &n);
	unsigned long desktop = p && n && p[0] < 65536 ? p[0] : 0;
	if (p) XFree(p);
	uvRect area = {0};
	// Some desktops supply the usable area of each monitor separately.
	char name[64];
	snprintf(name, sizeof name, "_GTK_WORKAREAS_D%lu", desktop);
	p = uvCardinals(XInternAtom(uvDpy, name, True), 0, 256, &n);
	if (p) {
		int64_t best = 0;
		for (unsigned long i=0; i+3<n; i+=4) {
			uvRect a = {(int32_t)p[i], (int32_t)p[i+1], (int)p[i+2], (int)p[i+3]};
			if (a.w <= 0 || a.h <= 0) continue;
			int64_t right = (int64_t)a.x+a.w, bottom = (int64_t)a.y+a.h;
			int64_t w = (right < win.x+win.w ? right : win.x+win.w) - (a.x>win.x ? a.x : win.x);
			int64_t h = (bottom < win.y+win.h ? bottom : win.y+win.h) - (a.y>win.y ? a.y : win.y);
			if (w>0 && h>0 && w*h>best) { best=w*h; area=a; }
		}
		XFree(p);
		if (best) return area;
	}
	p = uvCardinals(uvWork, 4*desktop, 4, &n);
	if (p) {
		if (n==4) area=(uvRect){(int32_t)p[0],(int32_t)p[1],(int)p[2],(int)p[3]};
		XFree(p);
	}
	return area;
}

static unsigned int uvMouse(int *rx,int *ry) {
	Window root,child;
	int x,y;
	unsigned int mask=0;
	XQueryPointer(uvDpy, uvRoot, &root,&child,rx,ry,&x,&y,&mask);
	return mask;
}
*/
import "C"

var x11 struct {
	ready, dragging, shift bool
	origin                 C.uvRect
}

func initX11(id uintptr) {
	x11.ready = C.uvInit(C.uintptr_t(id)) != 0
	x11.dragging = false
	if x11.ready {
		C.uvGeometry(&x11.origin)
	}
}

func closeX11() {
	x11.ready, x11.dragging = false, false
	C.uvClose()
}

func x11Supported() bool { return x11.ready }

func x11WorkHeight() int {
	var win C.uvRect
	if !x11.ready || C.uvGeometry(&win) == 0 {
		return 0
	}
	return max(0, int(C.uvWorkArea(win).h))
}

func x11SetTop(on bool) {
	if !x11.ready {
		return
	}
	if on {
		C.uvTop(1)
	} else {
		C.uvTop(0)
	}
}

func x11Raise() {
	if x11.ready {
		C.uvRaise()
	}
}

// Polling the root pointer also observes a drag owned by the window manager.
// Snap once on release, never while a drag is in progress or during resize.
func x11Snap() {
	if !x11.ready {
		return
	}
	var rx, ry C.int
	mask := C.uvMouse(&rx, &ry)
	if mask&C.Button1Mask != 0 {
		x11.dragging = true
		x11.shift = mask&C.ShiftMask != 0
		return
	}
	if !x11.dragging {
		return
	}
	x11.dragging = false
	prev := x11.origin
	if C.uvGeometry(&x11.origin) == 0 {
		return
	}
	win := x11.origin
	if x11.shift || mask&C.ShiftMask != 0 || (win.x == prev.x && win.y == prev.y) {
		return
	}
	// Ignore a button release elsewhere on the desktop after a programmatic move.
	if rx < win.x || rx >= win.x+win.w || ry < win.y || ry >= win.y+win.h {
		return
	}
	area := C.uvWorkArea(win)
	if area.w <= 0 || area.h <= 0 {
		return
	}
	// Client width is fixed in logical units and tracks Gio's DPI scale.
	threshold := max(1, (int(win.w)*12+width/2)/width)
	axis := func(pos, size, lo, span C.int) C.int {
		abs := func(i int) int { return max(i, -i) }
		delta := int(lo) - int(pos)
		if far := delta + int(span) - int(size); abs(far) < abs(delta) {
			delta = far
		}
		if abs(delta) > threshold {
			return pos
		}
		return pos + C.int(delta)
	}
	x, y := axis(win.x, win.w, area.x, area.w), axis(win.y, win.h, area.y, area.h)
	if x != win.x || y != win.y {
		C.uvReposition(x, y)
		x11.origin.x, x11.origin.y = x, y
	}
}
