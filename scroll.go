package main

// History positions count rows. Dashboard positions count logical pixels.
type scrollTrack struct {
	left, top, span     int
	visible, pos, limit int
}

func (s scrollTrack) thumb() (top, size float32) {
	if s.limit <= 0 {
		return float32(s.top), float32(s.span)
	}
	size = max(28, float32(s.span)*float32(s.visible)/float32(s.visible+s.limit))
	travel := float32(s.span) - size
	top = float32(s.top) + float32(max(0, min(s.pos, s.limit)))*travel/float32(s.limit)
	return top, size
}

func dashboardTrack() scrollTrack {
	span := height - barHeight - footerHeight
	return scrollTrack{left: 310, top: barHeight, span: span, visible: span, pos: dashboardScroll, limit: max(0, dashboardMaxScroll())}
}

func drawDashboardScroll() {
	track := dashboardTrack()
	if track.limit == 0 {
		return
	}
	top, size := track.thumb()
	box(311, 40, 5, float32(track.span), 2.5, panel)
	box(311, top, 5, size, 2.5, mix(panel, muted, 0.7))
}

var scrollDragging bool
var thumbGrip float32
var wheelRemainder int

func cancelScrollDrag() {
	scrollDragging = false
	thumbGrip = 0
}

func resetHistoryScroll() {
	wheelRemainder = 0
	if scrollDragging {
		releaseScroll()
	}
	cancelScrollDrag()
}

func scrollHistory(delta int) {
	next := max(0, min(offset+delta, historyTrack().limit))
	if next != offset {
		offset = next
		refreshView()
	}
}

func scrollDashboard(delta int) {
	next := max(0, min(dashboardScroll+delta, dashboardMaxScroll()))
	if next != dashboardScroll {
		dashboardScroll = next
		setHot(rect{})
		refreshView()
	}
}

func wheelHistory(delta int) {
	if scrollDragging || (page != records && page != home) {
		return
	}
	wheelRemainder += delta
	steps := -(wheelRemainder / 120)
	wheelRemainder %= 120
	if page == home {
		scrollDashboard(steps * 60)
	} else {
		scrollHistory(steps * 3)
	}
}

func historyPointer(h, m uintptr, x, y float32) bool {
	return historyTrack().pointer(h, m, x, y, scrollHistory)
}

func dashboardPointer(h, m uintptr, x, y float32) bool {
	return dashboardTrack().pointer(h, m, x, y, scrollDashboard)
}

func (s scrollTrack) pointer(h, m uintptr, x, y float32, move func(int)) bool {
	if s.limit <= 0 {
		if scrollDragging {
			resetHistoryScroll()
		}
		return false
	}
	top, size := s.thumb()
	if scrollDragging {
		fraction := max(0, min(1, (y-float32(s.top)-thumbGrip)/(float32(s.span)-size)))
		move(int(fraction*float32(s.limit)+0.5) - s.pos)
		if m == 0x202 {
			resetHistoryScroll()
		}
		return true
	}
	if m != 0x201 || x < float32(s.left) || x >= width || y < float32(s.top) || y >= float32(s.top+s.span) {
		return false
	}
	setHot(rect{})
	switch {
	case y < top:
		move(-s.visible)
	case y >= top+size:
		move(s.visible)
	default:
		thumbGrip = y - top
		scrollDragging = true
		captureScroll(h)
	}
	return true
}
