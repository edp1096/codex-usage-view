package main

import (
	"fmt"
	"strings"
	"time"
)

const (
	base  = 0x0e1018
	panel = 0x191c28
	edge  = 0x303546
	white = 0xf5f6ff
	muted = 0xa7aec5
	mint  = 0x63e5c4
	red   = 0xff948e
)

var names = [3]string{"ChatGPT", "OpenCode Go", "Command Code"}
var accents = [3]int{mint, 0xb2a0ff, 0xffb587}

type hit struct {
	rect
	action func()
	cursor uintptr
}

var hits []hit

func logo(x, y float32) {
	for i := range 3 {
		box(x+float32(i*9), y+float32(12-6*i), 6, float32(10+i*6), 2, mint)
	}
}

const width = 318

type rect struct{ l, t, r, b float32 }

func drawUI() {
	hits = nil
	hintText = ""
	box(0, 0, float32(width)+1, float32(height)+1, 0, base)
	windowBar()

	if page == home {
		dashboard()
		drawDashboardScroll()
	} else if page == addService {
		servicePicker()
	} else if page == records {
		timeline()
	} else if page == signingIn {
		loginScreen()
	} else if page == settings && slot == 0 {
		codexSettings()
	} else {
		form()
	}
	drawHint()
}
func wrappedText(y float32, rows int, color int, message string) {
	rest := strings.Join(strings.Fields(message), " ")
	for row := 0; row < rows && rest != ""; row++ {
		line := rest
		rest = ""
		n := 0
		for i, r := range line {
			n += 7
			if r > 127 {
				n += 5
			}
			if n > 270 {
				if s := strings.LastIndexByte(line[:i], 32); s > i/2 && row < rows-1 {
					i = s
				}
				rest = strings.TrimSpace(line[i:])
				line = line[:i]
				if row == rows-1 {
					line += "…"
				}
				break
			}
		}
		label(16, y+float32(row*18), 286, 18, 12, false, 0, color, line)
	}
}

func resetLabel(t time.Time) string {
	if t.IsZero() {
		return "초기화 시각 미제공"
	}
	d := time.Until(t)
	if d <= 0 {
		return "갱신 예정"
	}
	left := fmt.Sprintf("%d분", max(1, int(d.Minutes())))
	if d >= 24*time.Hour {
		left = fmt.Sprintf("%d일 %d시간", int(d.Hours())/24, int(d.Hours())%24)
	} else if d >= time.Hour {
		left = fmt.Sprintf("%d시간 %d분", int(d.Hours()), int(d.Minutes())%60)
	}
	return left + "  ·  " + t.Local().Format("01/02 15:04")
}

func cardError(y float32, message string) {
	line := ""
	n := 0
	for i, r := range message {
		n += 7
		if r > 127 {
			n += 6
		}
		if n > 266 {
			label(20, y, 278, 20, 12, false, 0, red, line)
			label(20, y+20, 278, 20, 12, false, 0, red, message[i:])
			return
		}
		line += string(r)
	}
	label(20, y, 278, 20, 12, false, 0, red, line)
}
