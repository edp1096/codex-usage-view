package main

import (
	"image"
	"image/color"
	"math"
	"strings"

	"gioui.org/f32"
	"gioui.org/font"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/op/clip"
	"gioui.org/op/paint"
	"gioui.org/unit"
	"gioui.org/widget"
	"gioui.org/widget/material"
	"golang.org/x/exp/shiny/materialdesign/icons"
)

// The frame owns a single logical coordinate space, shared with the editors.
var gtx layout.Context

var linuxTheme = func() *material.Theme {
	// NewTheme's default shaper searches system fonts, including CJK collections.
	th := material.NewTheme()
	th.Face = "Noto Sans, Noto Sans CJK KR, NanumGothic, sans-serif"
	th.Fg = linuxColor(white)
	th.Bg = linuxColor(base)
	th.ContrastBg = linuxColor(mint)
	th.ContrastFg = linuxColor(base)
	return th
}()

func linuxColor(hex int) color.NRGBA {
	return color.NRGBA{R: uint8(hex >> 16), G: uint8(hex >> 8), B: uint8(hex), A: 255}
}

func clipViewport(render func()) {
	defer clip.Rect(image.Rect(0, barHeight, width, height-footerHeight)).Push(gtx.Ops).Pop()
	render()
}

func logicalPixel(v float32) int { return int(math.Round(float64(v))) }

func box(x, y, w, h, radius float32, c int) {
	if w <= 0 || h <= 0 {
		return
	}
	bounds := image.Rect(logicalPixel(x), logicalPixel(y), logicalPixel(x+w), logicalPixel(y+h))
	if bounds.Empty() {
		return
	}
	r := min(logicalPixel(radius), bounds.Dx()/2, bounds.Dy()/2)
	paint.FillShape(gtx.Ops, linuxColor(c), clip.UniformRRect(bounds, r).Op(gtx.Ops))
}

func stroke(x1, y1, x2, y2, weight float32, c int) {
	var path clip.Path
	path.Begin(gtx.Ops)
	path.MoveTo(f32.Pt(x1, y1))
	path.LineTo(f32.Pt(x2, y2))
	paint.FillShape(gtx.Ops, linuxColor(c), clip.Stroke{Path: path.End(), Width: weight}.Op())
}

func label(x, y, w, h float32, size int, bold bool, align int, c int, s string) {
	if s == "" || w <= 0 || h <= 0 {
		return
	}
	ctx := gtx
	ctx.Constraints = layout.Exact(image.Pt(logicalPixel(w), logicalPixel(h)))
	defer op.Offset(image.Pt(logicalPixel(x), logicalPixel(y))).Push(ctx.Ops).Pop()
	defer clip.Rect{Max: ctx.Constraints.Max}.Push(ctx.Ops).Pop()
	l := material.Label(linuxTheme, unit.Sp(size), strings.ReplaceAll(s, "\x00", ""))
	l.MaxLines = 1
	l.Color = linuxColor(c)
	if bold {
		l.Font.Weight = font.SemiBold
	}
	direction := layout.W
	switch align {
	case 1:
		direction = layout.E
	case 2:
		direction = layout.Center
	}
	direction.Layout(ctx, func(c layout.Context) layout.Dimensions {
		c.Constraints.Min.Y=0
		return l.Layout(c)
	})
}

// The shared UI uses Segoe MDL2 codepoints as identifiers. Render the matching
// IconVG assets on Linux without requiring Microsoft's private-use font.
var linuxIcons = func() map[string]*widget.Icon {
	sources := map[string][]byte{
		"\ue70d": icons.NavigationExpandMore,
		"\ue70e": icons.NavigationExpandLess,
		"\ue710": icons.ContentAdd,
		"\ue711": icons.NavigationClose,
		"\ue72a": icons.NavigationArrowForward,
		"\ue72b": icons.NavigationArrowBack,
		"\ue72c": icons.NavigationRefresh,
		"\ue72e": icons.ActionLock,
		"\ue73e": icons.NavigationCheck,
		"\ue74d": icons.ActionDelete,
		"\ue774": icons.ActionLanguage,
		"\ue77b": icons.SocialPerson,
		"\ue783": icons.AlertErrorOutline,
		"\ue7e8": icons.ActionPowerSettingsNew,
		"\ue81c": icons.ActionHistory,
		"\ue838": icons.FileFolderOpen,
		"\ue8bb": icons.NavigationClose,
		"\ue8d7": icons.CommunicationVPNKey,
		"\ue921": icons.ContentRemove,
	}
	result := make(map[string]*widget.Icon, len(sources))
	for symbol, data := range sources {
		icon, err := widget.NewIcon(data)
		if err != nil {
			panic(err)
		}
		result[symbol] = icon
	}
	return result
}()

func glyph(x, y, w, h float32, size, c int, symbol string) {
	icon := linuxIcons[symbol]
	if icon == nil {
		return
	}
	// Material icons include a transparent margin inside the 24-unit view box.
	side := min(logicalPixel(w), logicalPixel(h), logicalPixel(1.2*float32(size)))
	ctx := gtx
	ctx.Constraints = layout.Exact(image.Pt(side, side))
	at := image.Pt(logicalPixel(x+(w-float32(side))/2), logicalPixel(y+(h-float32(side))/2))
	defer op.Offset(at).Push(ctx.Ops).Pop()
	icon.Layout(ctx, linuxColor(c))
}
