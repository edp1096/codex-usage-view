package main

const barHeight = 40

var hot, pressed rect
var tracking bool
var hintText string

func buttonAt(x, y float32) *hit {
	for i := range hits {
		b := &hits[i]
		if x >= b.l && x < b.r && y >= b.t && y < b.b {
			return b
		}
	}
	return nil
}
func setHot(r rect) {
	if hot != r {
		hot = r
		refreshView()
	}
}
func mix(a, b int, t float32) int {
	v := 0
	for _, shift := range []uint{0, 8, 16} {
		x, y := a>>shift&255, b>>shift&255
		v |= int(float32(x)+float32(y-x)*t+0.5) << shift
	}
	return v
}
func actionArea(x, y, w, h float32, action func()) rect {
	r := rect{x, y, x + w, y + h}
	if viewportActive {
		r.t = max(r.t, barHeight)
		r.b = min(r.b, float32(height-footerHeight))
		if r.t >= r.b {
			return r
		}
	}
	hits = append(hits, hit{r, action, 32649})
	return r
}

func windowToggle(x float32, name, symbol string, on bool, action func()) {
	tint := muted
	if on {
		tint = mint
		name += " 끄기"
	} else {
		name += " 켜기"
	}
	iconButton(x, 3, 34, name, symbol, tint, on, action)
}
func tool(x, y, w, h float32, name, symbol string, action func()) {
	r := actionArea(x, y, w, h, action)
	fg := muted
	size, rad := 16, float32(8)
	if y == 0 {
		size = 12
		rad = 0
	}
	if hot == r {
		hintText = name
		fill := edge
		if name == "닫기" {
			fill = 0xd73950
		}
		if pressed == r {
			fill = mix(fill, base, 0.24)
		}
		box(x, y, w, h, rad, fill)
		fg = white
	}
	glyph(x, y, w, h, size, fg, symbol)
}
func drawHint() {
	if hintText == "" || pressed != (rect{}) {
		return
	}
	w := float32(22)
	for _, c := range hintText {
		if c > 127 {
			w += 12
		} else {
			w += 7
		}
	}
	x := max(6, min((hot.l+hot.r-w)/2, float32(width)-w-6))
	y := hot.t - 33
	if y < 4 {
		y = hot.b + 5
	}
	box(x, y+2, w, 28, 8, 0x080a12)
	box(x, y, w, 28, 8, 0xe4e9fa)
	label(x, y, w, 28, 12, true, 2, base, hintText)
}

const ice = 0x8ebdff
const rose = 0xff829c

func usageLink(x, y float32, service int) {
	iconButton(x, y, 34, "웹에서 사용량 확인", "external", 0xc1c7df, false, func() { openPage(usagePages[service]) })
}

func iconButton(x, y, size float32, name, symbol string, tint int, solid bool, action func()) {
	r := actionArea(x, y, size, size, action)
	fg, fill := tint, mix(panel, tint, 0.115)
	if symbol == "external" && page == settings {
		fill = base
	} else if symbol == "sliders" || symbol == "\ue81c" || symbol == "external" {
		fill = panel
	}
	if solid {
		fg, fill = base, tint
	}
	if hot == r {
		hintText = name
		fill = mix(fill, tint, 0.26)
		if solid {
			fill = mix(fill, white, 0.22)
		}
	}
	if pressed == r {
		fill = mix(fill, base, 0.28)
	}
	box(x+4, y+4, size-8, size-8, 6, fill)
	cx, cy := x+size/2, y+size/2
	if pressed == r {
		cy++
	}
	switch symbol {
	case "pin":
		stroke(cx+1, cy-7, cx+7, cy-1, 1.65, fg)
		stroke(cx+2, cy-6, cx-3, cy-2, 1.5, fg)
		stroke(cx+6, cy-2, cx+2, cy+3, 1.5, fg)
		stroke(cx-3, cy-2, cx-6, cy-2, 1.5, fg)
		stroke(cx+2, cy+3, cx+2, cy+6, 1.5, fg)
		stroke(cx-6, cy-2, cx+2, cy+6, 1.5, fg)
		stroke(cx-2, cy+2, cx-7, cy+7, 1.5, fg)
	case "magnet":
		box(cx-7, cy-6, 14, 14, 7, fg)
		box(cx-7, cy-7, 14, 8, 0, fg)
		box(cx-4.4, cy-3, 8.8, 8.4, 4.2, fill)
		box(cx-4.4, cy-8, 8.8, 9, 0, fill)
		box(cx-8, cy-4, 16, 1.5, 0, fill)
	case "external":
		box(cx-8, cy-6, 14, 14, 3, fg)
		box(cx-6.4, cy-4.4, 10.8, 10.8, 1.6, fill)
		box(cx-2, cy-7, 10, 10, 0, fill)
		stroke(cx-1, cy+1, cx+7, cy-7, 1.8, fg)
		stroke(cx+1, cy-7, cx+7, cy-7, 1.8, fg)
		stroke(cx+7, cy-7, cx+7, cy-1, 1.8, fg)
	case "wallet":
		box(cx-9, cy-7, 16, 12, 3, fg)
		box(cx-7, cy-5.5, 12, 5, 1, fill)
		box(cx-9, cy-4, 18, 12, 2.5, fg)
		box(cx+1, cy-1, 9, 6, 2, fill)
		box(cx+3, cy+1, 2, 2, 1, fg)
	case "sliders":
		for i := range 2 {
			yy, xx := cy-4+8*float32(i), cx+3-6*float32(i)
			stroke(cx-8, yy, cx+8, yy, 1.6, fg)
			box(xx-3.2, yy-3.2, 6.4, 6.4, 3.2, fg)
			box(xx-1.5, yy-1.5, 3, 3, 1.5, fill)
		}
	default:
		glyph(x, cy-size/2, size, size, int(size*0.46), fg, symbol)
	}
}

func meter(x, y, w, percent float32, c int) {
	box(x, y, w, 4, 2, edge)
	if percent > 0 {
		fill := w * percent / 100
		box(x, y, fill, 4, min(2, fill/2), c)
	}
}
