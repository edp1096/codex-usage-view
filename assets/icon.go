//go:build ignore

// Run from repository root with go run ./assets/icon.go.
package main

import (
	"bytes"
	"encoding/binary"
	"image"
	"image/color"
	"image/png"
	"os"
)

func main() {
	sizes := []int{16, 24, 32, 48, 64, 128, 256}
	var header, data bytes.Buffer
	put := func(x any) {
		if err := binary.Write(&header, binary.LittleEndian, x); err != nil {
			panic(err)
		}
	}
	put([3]uint16{0, 1, uint16(len(sizes))})
	for _, s := range sizes {
		im := image.NewRGBA(image.Rect(0, 0, s, s))
		for j := range s {
			for i := range s {
				x, y := (i*32+16)/s, (j*32+16)/s
				dx, dy := max(0, 6-x, x-25), max(0, 6-y, y-25)
				if dx*dx+dy*dy > 40 {
					continue
				}
				c := color.RGBA{13, 20, 31, 255}
				if x >= 5 && x <= 26 && y >= 5 && y < 27 && (x-5)%8 < 6 && y >= 17-(x-5)/8*6 {
					c = color.RGBA{104, 228, 193, 255}
				}
				im.SetRGBA(i, j, c)
			}
		}
		offset := data.Len()
		if err := png.Encode(&data, im); err != nil {
			panic(err)
		}
		put([4]byte{byte(s), byte(s), 0, 0})
		put([2]uint16{1, 32})
		put([2]uint32{uint32(data.Len() - offset), uint32(offset + 6 + 16*len(sizes))})
	}
	if err := os.WriteFile("assets/usage.ico", append(header.Bytes(), data.Bytes()...), 0644); err != nil {
		panic(err)
	}
}
