package main

import (
	"image"
	"image/png"
	"math"
	"os"
	"testing"
	"time"
	"unsafe"
	"usageview/internal/provider"
)

// Draw the actual Direct2D layout into a private test bitmap, without showing a window.
func preview(t *testing.T) {
	path := os.Getenv("CUV_PREVIEW")
	if path == "" {
		return
	}
	sampleUsage()
	renderPreview(t, path)
}

func sampleUsage() {
	for i := range states {
		states[i] = status{sample: sample{At: time.Now()}}
		states[i].Report = provider.Report{Plan: []string{"PLUS", "GO", "GOAT"}[i]}
		for j, l := range []string{"5시간", "주간", "월간"} {
			if i == 0 && j == 2 {
				continue
			}
			states[i].Report.Windows = append(states[i].Report.Windows, provider.Window{
				Label:     l,
				Used:      float64(13 + i*9 + j*21),
				Reset:     time.Now().Add(time.Hour * time.Duration(3+j*49)),
				Estimated: i == 2 && l == "월간",
			})
		}
	}
	states[2].Report.Detail = "월 잔액 $27.00 · 추가 $5.00"
}

func renderPreview(t *testing.T, path string) {
	draw.drop()
	props := [7]uint32{1: 87, 2: 3, 3: math.Float32bits(96), 4: math.Float32bits(96)}
	must(draw.factory.call(16, uintptr(unsafe.Pointer(&props)), uintptr(unsafe.Pointer(&draw.target))))
	col := rgba{a: 1}
	must(draw.target.call(8, uintptr(unsafe.Pointer(&col)), 0, uintptr(unsafe.Pointer(&draw.brush))))
	dc, _, _ := gdi.NewProc("CreateCompatibleDC").Call(0)
	defer gdi.NewProc("DeleteDC").Call(dc)
	var bits unsafe.Pointer
	bmi := [11]int32{40, int32(width), -int32(height), 32<<16 | 1}
	bitmap, _, _ := gdi.NewProc("CreateDIBSection").Call(dc, uintptr(unsafe.Pointer(&bmi)), 0, uintptr(unsafe.Pointer(&bits)), 0, 0)
	defer gdi.NewProc("DeleteObject").Call(bitmap)
	old, _, _ := gdi.NewProc("SelectObject").Call(dc, bitmap)
	defer gdi.NewProc("SelectObject").Call(dc, old)
	b := bounds{0, 0, int32(width), int32(height)}
	must(draw.target.call(57, dc, uintptr(unsafe.Pointer(&b))))
	paint()
	img := image.NewRGBA(image.Rect(0, 0, width, height))
	for i, c := range unsafe.Slice((*uint32)(bits), width*height) {
		j := 4 * i
		img.Pix[j] = byte(c >> 16)
		img.Pix[j+1] = byte(c >> 8)
		img.Pix[j+2] = byte(c)
		img.Pix[j+3] = 255
	}
	f, e := os.Create(path)
	if e != nil {
		t.Fatal(e)
	}
	defer f.Close()
	if e = png.Encode(f, img); e != nil {
		t.Fatal(e)
	}
	draw.drop()
}
