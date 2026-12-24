package main

const formReferenceHeight = 566
const formRange = formReferenceHeight - minHeight

// Interpolate between the two layouts without shrinking text or click targets.
// Taller windows center the form while keeping the footer at the bottom.
func formY(short, standard int) int {
	if height >= formReferenceHeight {
		return standard + (height-formReferenceHeight)/2
	}
	return short + ((standard-short)*(height-minHeight)+formRange/2)/formRange
}

func footerY() float32 {
	return float32(height - 53 + max(0, formReferenceHeight-height)*9/formRange)
}
func footerCenter() float32 { return (float32(height) + footerY() - 1) / 2 }

// Native edit controls and their painted borders share the same geometry.
func inputLayout(i int) (y, w int) {
	if page == locked {
		if !creating {
			return formY(162, 360), 244
		}
		if i == 0 {
			return formY(134, 326), 286
		}
		return formY(196, 392), 244
	}
	if slot == 0 {
		return formY(178, 378), 244
	}
	return formY(142, 338), 244
}

// A dotted field and three concentric rings echo the dashboard's service colors.
func emblem(standard int, accent int, symbol string) {
	const cx float32 = 159
	f := min(float32(1), float32(height-minHeight)/formRange)
	if f < .3 {
		return
	}
	cy := float32(formY(46, standard))
	for x := -11; x <= 11; x++ {
		for y := -6; y <= 6; y++ {
			d := float32(x*x + 2*y*y)
			if d > 126 {
				continue
			}
			box(cx+float32(x*12)*f-1, cy+float32(y*12)*f-1, 2, 2, 1, mix(base, accent, 0.22*(1-d/127)))
		}
	}
	for i, r := range []float32{79, 60, 42} {
		r *= f
		c := mix(base, accent, []float32{.105, .19, .36}[i])
		box(cx-r, cy-r, 2*r, 2*r, r, c)
		r--
		box(cx-r, cy-r, 2*r, 2*r, r, mix(base, accent, []float32{.02, .045, .125}[i]))
	}
	for i, p := range [][2]float32{{-63, -48}, {52, -30}, {35, 71}} {
		x, y := cx+p[0]*f, cy+p[1]*f
		box(x-6*f, y-6*f, 12*f, 12*f, 6*f, mix(base, accents[i], .17))
		box(x-3*f, y-3*f, 6*f, 6*f, 3*f, accents[i])
	}
	glyph(cx-32*f, cy-32*f, 64*f, 64*f, int(32*f+.5), accent, symbol)
}
func formTitle(y float32, title, sub string) {
	label(10, y, 298, 34, 21, true, 2, white, title)
	label(10, y+37, 298, 23, 12, false, 2, muted, sub)
}
func formFooter(text string) {
	y := footerCenter() - 15
	box(16, footerY(), 286, 1, 0, edge)
	glyph(16, y, 18, 30, 14, muted, "\ue72e")
	label(41, y, 223, 30, 11, false, 0, muted, text)
}
func form() {
	if page == settings {
		apiSettings()
		return
	}
	title, sub, action := "잠금 해제", "잠금을 풀면 연결된 서비스의 사용량을 조회합니다.", "잠금 해제"
	first, _ := inputLayout(0)
	top := float32(first)
	center := 164
	if creating {
		title, sub, action = "마스터 비밀번호 만들기", "이 폴더에 저장할 인증 정보와 이력을 보호합니다.", "암호화 저장소 만들기"
		center = 146
		second, _ := inputLayout(1)
		top = float32(second)
		label(16, top-26, 250, 22, 12, true, 0, white, "비밀번호 확인")
		label(200, float32(first-26), 102, 22, 11, false, 1, muted, "1자 이상")
		inputBox(1)
	}
	emblem(center, mint, "\ue72e")
	formTitle(float32(formY(46, center+88)), title, sub)
	label(16, float32(first-26), 178, 22, 12, true, 0, white, "마스터 비밀번호")
	inputBox(0)
	iconButton(264, top-2, 38, action, "\ue72a", mint, true, submit)
	if note != "" {
		y := min(top+44, footerY()-38)
		wrappedText(y, min(3, int((footerY()-y)/18)), red, note)
	} else if creating {
		label(16, top+43, 286, 25, 11, false, 0, muted, "비밀번호를 잊으면 인증 정보를 복구할 수 없습니다.")
	} else {
		label(16, top+43, 286, 22, 11, false, 0, muted, "Enter로 잠금 해제")
	}
	formFooter("로컬 암호화  ·  AES-256-GCM")
	iconButton(268, footerCenter()-17, 34, "종료", "\ue7e8", rose, false, quit)
}
