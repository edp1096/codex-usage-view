package main

func loginScreen() {
	title, color, symbol := "ChatGPT 연결 실패", rose, "\ue783"
	message := loginNote
	if loginBusy {
		title, color, symbol = "ChatGPT 연결 중", mint, "\ue774"
		if message == "" {
			message = "브라우저에서 로그인을 완료하세요. 사용량을 확인하면 대시보드로 돌아갑니다."
		}
	}
	emblem(153, color, symbol)
	label(16, float32(formY(48, 245)), 286, 36, 21, true, 2, white, title)
	wrappedText(float32(formY(99, 303)), 6, muted, message)
	formFooter("인증 정보는 이 폴더에 암호화해 저장합니다.")
	actionY := float32(formY(220, 429))
	if loginBusy {
		iconButton(140, actionY, 38, "로그인 취소", "\ue711", rose, false, stopLogin)
		return
	}
	iconButton(12, 50, 36, "돌아가기", "\ue72b", ice, false, stopLogin)
	x := float32(140)
	if availableLogin {
		iconButton(117, actionY, 38, "Codex 다시 로그인", "\ue72c", mint, true, beginLogin)
		x = 163
	}
	iconButton(x, actionY, 38, "인증 정보 변경", "sliders", mint, !availableLogin, func() { setup(0) })
}

func settingsHeading(sub string) {
	iconButton(12, 50, 36, "돌아가기", "\ue72b", ice, false, back)
	if session.Keys[slot] != "" {
		iconButton(270, 50, 36, "연결 해제", "\ue74d", rose, false, removeKey)
	}
	emblem(140, accents[slot], "\ue8d7")
	formTitle(float32(formY(49, 224)), names[slot], sub)
	formFooter("인증 정보는 이 폴더에 암호화해 저장합니다.")
}
func codexSettings() {
	sub := "인증 파일을 선택하거나 토큰을 입력하세요."
	if availableLogin || hasLocalAuth {
		sub = "로그인하거나 인증 파일을 선택하세요."
	}
	settingsHeading(sub)
	x := float32(140)
	row := float32(formY(110, 293))
	if hasLocalAuth {
		x -= 22
	}
	if availableLogin {
		x -= 22
	}
	if hasLocalAuth {
		iconButton(x, row, 38, "기존 로그인 사용", "\ue77b", mint, true, useLocalAuth)
		x += 44
	}
	if availableLogin {
		iconButton(x, row, 38, "브라우저 로그인", "\ue774", ice, !hasLocalAuth, beginLogin)
		x += 44
	}
	iconButton(x, row, 38, "auth.json 직접 선택", "\ue838", accents[1], !hasLocalAuth && !availableLogin, chooseCodex)
	y, _ := inputLayout(0)
	label(16, float32(y-29), 286, 24, 12, true, 0, white, "OAuth 액세스 토큰 또는 Codex 개인 토큰")
	inputBox(0)
	iconButton(264, float32(y-2), 38, "토큰 확인 및 저장", "\ue73e", mint, true, submit)
	messageY := float32(formY(218, 423))
	if note != "" {
		wrappedText(messageY, min(4, int((footerY()-messageY)/18)), red, note)
		return
	}
	hint := "조회에 성공하면 토큰을 저장합니다."
	if session.LocalCodex {
		hint = "이 PC에서 같은 계정의 새 토큰을 확인합니다."
	} else if codexSource != "" {
		hint = "잠금 또는 종료 전까지 파일과 동기화합니다."
	} else if session.Keys[0] != "" {
		hint = "저장하면 기존 토큰을 교체합니다."
	}
	label(16, messageY, 286, 18, 12, false, 0, muted, hint)
	label(16, float32(formY(242, 451)), 286, 22, 12, false, 0, muted, "일반 API 키로는 구독 한도를 볼 수 없습니다.")
}
func apiSettings() {
	sub := "API 키를 연결해 잔여량을 확인하세요."
	if session.Keys[slot] != "" {
		sub = "새 키를 저장하면 기존 키를 교체합니다."
	}
	settingsHeading(sub)
	y, _ := inputLayout(0)
	label(16, float32(y-28), 286, 22, 12, true, 0, white, "API 키")
	inputBox(0)
	iconButton(264, float32(y-2), 38, "API 키 저장 및 조회", "\ue73e", accents[slot], true, submit)
	messageY := float32(y + 45)
	if note != "" {
		wrappedText(messageY, min(5, int((footerY()-messageY)/18)), red, note)
		return
	}
	wrappedText(messageY, 2, muted, "저장 후 바로 사용량을 조회합니다.")
	usageLink(268, footerCenter()-17, slot)
}
