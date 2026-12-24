package main

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"unsafe"

	"usageview/internal/login"
)

const loginMessage = 0x8003

func loginNotifier() func() {
	window := hwnd
	return func() { api("PostMessageW", window, loginMessage, 0, 0) }
}

func beginLogin() {
	if session == nil || loginBusy {
		return
	}
	exe, err := login.Find()
	if err != nil {
		setup(0)
		note = "설치된 codex.exe가 없습니다. 파일 또는 토큰을 선택하세요."
		return
	}
	// Show non-standard PATH candidates before launching a third-party binary.
	standard := filepath.Join(os.Getenv("LOCALAPPDATA"), "Programs", "OpenAI", "Codex", "bin", "codex.exe")
	if !strings.EqualFold(exe, standard) {
		text := "이 경로의 Codex로 브라우저 로그인을 시작할까요?\n\n" + exe
		if api("MessageBoxW", hwnd, uintptr(unsafe.Pointer(u(text))), uintptr(unsafe.Pointer(u("Codex 실행 경로"))), 0x124) != 6 || session == nil {
			return
		}
	}
	launchSignIn("", "", false, func(ctx context.Context) (string, error) {
		return login.LoginToken(ctx, exe, login.Run)
	})
}
