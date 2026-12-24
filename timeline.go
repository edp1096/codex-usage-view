package main

import "fmt"

const (
	trackTop   = 104
	historyRow = 41
)

func historyTrack() scrollTrack {
	span := height - trackTop - 52
	visible := max(1, span/historyRow)
	return scrollTrack{left: 296, top: trackTop, span: span, visible: visible, pos: offset, limit: max(0, len(samples)-visible)}
}

func timeline() {
	accent := accents[slot]
	n := len(samples)
	track := historyTrack()
	offset = max(0, min(offset, track.limit))
	end := min(n, offset+track.visible)
	iconButton(8, 44, 36, "돌아가기", "\ue72b", ice, false, back)
	label(50, 44, 250, 36, 15, true, 0, white, names[slot]+"  ·  조회 이력")
	label(16, 79, 218, 20, 11, false, 0, muted, "최근 30일  ·  최대 50건  ·  잔여율")
	label(236, 79, 64, 20, 12, true, 1, accent, fmt.Sprintf("%d건", n))
	if n == 0 {
		box(8, 105, 302, 56, 8, panel)
		label(16, 105, 286, 56, 13, false, 2, muted, "저장된 조회 이력이 없습니다.")
		return
	}
	for i := offset; i < end; i++ {
		s := samples[i]
		y := float32(trackTop + historyRow*(i-offset))
		box(8, y, 287, 37, 6, panel)
		t := s.At.Local()
		label(19, y+1, 62, 16, 10, false, 0, muted, t.Format("01/02"))
		label(19, y+16, 62, 19, 12, true, 0, white, t.Format("15:04:05"))
		box(83, y+7, 1, 23, 0, edge)
		if len(s.Report.Windows) == 0 {
			label(89, y, 195, 37, 11, true, 1, accent, s.Report.Detail)
			continue
		}
		for j, w := range s.Report.Windows {
			x := float32(89 + 65*j)
			remaining := max(0, min(100, 100-w.Used))
			color := accent
			if remaining <= 20 {
				color = rose
			}
			label(x, y+1, 65, 16, 10, false, 1, muted, windowCaption(w.Label, w.Estimated))
			label(x, y+16, 65, 19, 12, true, 1, color, fmt.Sprintf("%.1f%%", remaining))
		}
	}
	if track.limit > 0 {
		top, size := track.thumb()
		box(300, trackTop, 10, float32(track.span), 5, panel)
		box(302, top, 6, size, 3, mix(panel, accent, 0.65))
	}
	y := float32(height - 44)
	if offset > 0 {
		iconButton(8, y, 36, "위로", "\ue70e", ice, false, func() { scrollHistory(-1) })
	}
	label(54, y, 210, 36, 12, true, 2, muted, fmt.Sprintf("%d–%d  /  %d건", offset+1, end, n))
	if end < n {
		iconButton(274, y, 36, "아래로", "\ue70d", ice, false, func() { scrollHistory(1) })
	}
}
