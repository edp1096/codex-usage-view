package main

import (
	"fmt"
	"strings"
)

func dashboard() {
	withViewport(dashboardCards)
	y := float32(height - footerHeight)
	n := len(activeServices())
	foot := "5분마다 자동 조회  ·  닫으면 트레이로 이동"
	if n == 0 {
		foot = "닫으면 트레이로 이동"
	}
	if warning != "" {
		foot = warning
	}
	span := float32(250)
	if n > 0 && n < len(names) {
		span = 218
		iconButton(237, y+3, 34, "서비스 추가", "\ue710", mint, false, openAddService)
	}
	label(14, y+2, span, 36, 11, false, 0, muted, foot)
	iconButton(275, y+3, 34, "종료", "\ue7e8", rose, false, quit)
}

func dashboardCards() {
	services := activeServices()
	if len(services) == 0 {
		center := float32(height) / 2
		box(8, center-90, 302, 180, 9, edge)
		box(9, center-89, 300, 178, 8, panel)
		iconButton(135, center-62, 48, "서비스 추가", "\ue710", mint, true, openAddService)
		label(16, center-1, 286, 30, 16, true, 2, white, "첫 서비스를 연결하세요")
		label(16, center+33, 286, 22, 12, false, 2, muted, "연결한 서비스의 잔여량을 여기에 표시합니다.")
		return
	}
	y := float32(cardStart - dashboardScroll)
	if len(services) == 1 {
		y += float32(height-cardStart-footerHeight-cardHeight(services[0])) / 2
	}
	for _, i := range services {
		s := states[i]
		h := float32(cardHeight(i))
		a := accents[i]
		box(8, y, 302, h, 9, 0x2b2f3e)
		box(9, y+1, 300, h-2, 8, panel)
		box(19, y+16, 8, 8, 4, a)
		label(33, y, 105, 40, 13, true, 0, white, names[i])
		if plan := strings.ToUpper(s.Report.Plan); plan != "" {
			x := [3]float32{91, 124, 137}[i]
			w := min(200-x, max(30, float32(len([]rune(plan))*7+10)))
			if i == 0 {
				w = min(w, 167-x)
			}
			box(x, y+11, w, 18, 4, mix(panel, a, 0.10))
			label(x, y+11, w, 18, 10, true, 2, a, plan)
		}
		if i == 0 {
			iconButton(170, y+3, 34, "API 잔액", "wallet", 0xffce72, false, openGrants)
		}
		usageLink(204, y+3, i)
		top := y
		y += h + cardGap
		if db != nil {
			iconButton(238, top+3, 34, "조회 이력", "\ue81c", ice, false, func() { historyView(i) })
		}
		iconButton(272, top+3, 34, "설정", "sliders", 0xc1c7df, false, func() { setup(i) })
		if s.busy {
			label(20, top+45, 278, 26, 13, false, 0, muted, "사용량 조회 중…")
			continue
		}
		if s.problem != "" {
			cardError(top+39, s.problem)
			if i == 0 {
				if availableLogin {
					iconButton(16, top+85, 36, "Codex 다시 로그인", "\ue774", mint, true, beginLogin)
				} else if hasLocalAuth {
					iconButton(16, top+85, 36, "기존 로그인 사용", "\ue77b", mint, true, useLocalAuth)
				} else {
					iconButton(16, top+85, 36, "인증 정보 변경", "sliders", mint, true, func() { setup(0) })
				}
			}
			continue
		}
		resetX := float32(63)
		for _, m := range s.Report.Windows {
			if m.Estimated {
				resetX = 81
				break
			}
		}
		for j, m := range s.Report.Windows {
			r := top + 35 + float32(j)*34
			p := max(0, min(100, 100-m.Used))
			c := mint
			if p <= 20 {
				c = rose
			} else if p <= 40 {
				c = 0xf5b873
			}
			label(20, r, resetX-21, 21, 12, true, 0, white, windowCaption(m.Label, m.Estimated))
			label(resetX, r, 241-resetX, 21, 11, false, 0, muted, resetLabel(m.Reset))
			label(242, r, 56, 21, 13, true, 1, c, fmt.Sprintf("%.1f%%", p))
			meter(20, r+24, 278, float32(p), c)
		}
		label(20, top+h-24, 192, 20, 11, false, 0, muted, s.Report.Detail)
		label(212, top+h-24, 86, 20, 11, false, 1, muted, s.At.Format("15:04:05")+" 조회")
	}
}

func windowCaption(name string, estimated bool) string {
	if estimated {
		return name + " 추정"
	}
	return name
}

func servicePicker() {
	iconButton(12, 50, 34, "돌아가기", "\ue72b", ice, false, back)
	label(56, 50, 244, 34, 16, true, 0, white, "서비스 추가")
	y := float32(100)
	for i, name := range names {
		if session.Keys[i] != "" {
			continue
		}
		last := float32(238)
		if i == 0 {
			last = 204
		}
		r := actionArea(8, y, last-8, 60, func() { setup(i) })
		border, fill := edge, panel
		if hot == r {
			border = accents[i]
			fill = mix(panel, border, 0.08)
		}
		if pressed == r {
			fill = mix(panel, accents[i], 0.16)
		}
		box(8, y, 302, 60, 9, border)
		box(9, y+1, 300, 58, 8, fill)
		box(21, y+17, 8, 8, 4, accents[i])
		label(38, y+7, last-40, 25, 14, true, 0, white, name)
		method := "API 키"
		if i == 0 {
			method = "Codex 로그인 또는 토큰"
			iconButton(204, y+13, 34, "API 잔액", "wallet", 0xffce72, false, openGrants)
		}
		label(38, y+30, last-40, 22, 12, false, 0, muted, method)
		usageLink(238, y+13, i)
		iconButton(272, y+13, 34, name+" 연결", "\ue710", accents[i], false, func() { setup(i) })
		y += 68
	}
}
