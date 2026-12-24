package main

import (
	"golang.org/x/sys/windows"
	"math"
	"syscall"
	"unsafe"
)

type rounded struct {
	box  rect
	x, y float32
}
type rgba struct{ r, g, b, a float32 }
type com struct{ vt *[64]uintptr }

//go:uintptrescapes
func (c *com) call(i int, args ...uintptr) uintptr {
	r, _, _ := syscall.SyscallN(c.vt[i], append([]uintptr{uintptr(unsafe.Pointer(c))}, args...)...)
	return r
}
func (c *com) release() {
	if c != nil {
		c.call(2)
	}
}

type canvas struct {
	factory, write, target, brush *com
	fonts                         map[int]*com
}

var draw canvas

func u(s string) *uint16 { p, _ := windows.UTF16PtrFromString(s); return p }
func must(r uintptr) {
	if int32(r) < 0 {
		panic(syscall.Errno(r))
	}
}
func (c *canvas) init(hwnd uintptr, w, h int32) {
	c.fonts = map[int]*com{}
	iid := windows.GUID{Data1: 0x06152247, Data2: 0x6f50, Data3: 0x465a, Data4: [8]byte{0x92, 0x45, 0x11, 0x8b, 0xfd, 0x3b, 0x60, 0x07}}
	r, _, _ := windows.NewLazySystemDLL("d2d1.dll").NewProc("D2D1CreateFactory").Call(0, uintptr(unsafe.Pointer(&iid)), 0, uintptr(unsafe.Pointer(&c.factory)))
	must(r)
	iid = windows.GUID{Data1: 0xb859ee5a, Data2: 0xd838, Data3: 0x4b5b, Data4: [8]byte{0xa2, 0xe8, 0x1a, 0xdc, 0x7d, 0x93, 0xdb, 0x48}}
	r, _, _ = windows.NewLazySystemDLL("dwrite.dll").NewProc("DWriteCreateFactory").Call(0, uintptr(unsafe.Pointer(&iid)), uintptr(unsafe.Pointer(&c.write)))
	must(r)
	c.makeTarget(hwnd, w, h)
}
func (c *canvas) makeTarget(hwnd uintptr, w, h int32) {
	props := [7]uint32{3: math.Float32bits(scale * 96), 4: math.Float32bits(scale * 96)}
	win := struct {
		hwnd    uintptr
		w, h    int32
		options uint32
	}{hwnd, w, h, 0}
	must(c.factory.call(14, uintptr(unsafe.Pointer(&props)), uintptr(unsafe.Pointer(&win)), uintptr(unsafe.Pointer(&c.target))))
	color := rgba{a: 1}
	must(c.target.call(8, uintptr(unsafe.Pointer(&color)), 0, uintptr(unsafe.Pointer(&c.brush))))
}
func (c *canvas) drop() { c.brush.release(); c.target.release(); c.target = nil; c.brush = nil }
func (c *canvas) close() {
	c.drop()
	for _, f := range c.fonts {
		f.release()
	}
	c.write.release()
	c.factory.release()
}
func ink(hex int) uintptr {
	v := rgba{float32(hex>>16&255) / 255, float32(hex>>8&255) / 255, float32(hex&255) / 255, 1}
	draw.brush.call(8, uintptr(unsafe.Pointer(&v)))
	return uintptr(unsafe.Pointer(draw.brush))
}
func box(x, y, w, h, r float32, color int) {
	a := rounded{rect{x, y, x + w, y + h}, r, r}
	draw.target.call(19, uintptr(unsafe.Pointer(&a)), ink(color))
}
func label(x, y, width, height float32, size int, bold bool, align int, color int, s string) {
	drawString(x, y, width, height, size, bold, align, color, s, false)
}
func glyph(x, y, w, h float32, size, color int, symbol string) {
	drawString(x, y, w, h, size, false, 2, color, symbol, true)
}
func drawString(x, y, width, height float32, size int, bold bool, align int, color int, s string, iconFont bool) {
	if s == "" {
		return
	}
	weight := 400
	if bold {
		weight = 600
	}
	key := size*10000 + weight + align
	family := "Segoe UI"
	if iconFont {
		family = "Segoe MDL2 Assets"
		key = -key
	}
	f := draw.fonts[key]
	if f == nil {
		must(draw.write.call(15, uintptr(unsafe.Pointer(u(family))), 0, uintptr(weight), 0, 5, uintptr(math.Float32bits(float32(size))), uintptr(unsafe.Pointer(u("ko-KR"))), uintptr(unsafe.Pointer(&f))))
		f.call(3, uintptr(align))
		f.call(4, 2)
		f.call(5, 1)
		draw.fonts[key] = f
	}
	a := rect{x, y, x + width, y + height}
	chars := syscall.StringToUTF16(sanitized(s))
	draw.target.call(27, uintptr(unsafe.Pointer(&chars[0])), uintptr(len(chars)-1), uintptr(unsafe.Pointer(f)), uintptr(unsafe.Pointer(&a)), ink(color), 2, 0)
}
