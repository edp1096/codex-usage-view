package main

import (
	"context"

	"usageview/internal/login"
)

func loginNotifier() func() { return signalLogin }

func beginLogin() {
	if session == nil || loginBusy {
		return
	}
	exe, err := login.Find()
	if err != nil {
		setup(0)
		note = "설치된 Codex가 없습니다. 파일 또는 토큰을 선택하세요."
		return
	}
	owner := session
	confirm("이 경로의 Codex로 브라우저 로그인을 시작할까요?\n\n"+exe, func() {
		if session != owner || loginBusy {
			return
		}
		launchSignIn("", "", false, func(ctx context.Context) (string, error) {
			return login.LoginToken(ctx, exe, login.Run)
		})
	})
}
