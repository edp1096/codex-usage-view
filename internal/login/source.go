package login

import (
	"context"
	"errors"
	"os"
	"path/filepath"

	"usageview/internal/provider"
)

type CleanupError struct{ Home string }

func (e *CleanupError) Error() string {
	return "임시 인증 파일 삭제 실패 · 폴더를 직접 삭제하세요. " + e.Home
}

// Existing only checks metadata. The caller decides when to import the file.
func Existing() string {
	home := os.Getenv("CODEX_HOME")
	if home == "" {
		user, err := os.UserHomeDir()
		if err != nil {
			return ""
		}
		home = filepath.Join(user, ".codex")
	}
	path, err := filepath.Abs(filepath.Join(home, "auth.json"))
	if err != nil {
		return ""
	}
	if info, err := os.Stat(path); err == nil && info.Mode().IsRegular() {
		return path
	}
	return ""
}

// LoginToken never changes process-wide CODEX_HOME. run must wait for the
// child to exit before returning, including when the context is cancelled.
func LoginToken(ctx context.Context, exe string, run func(context.Context, string, string) error) (token string, err error) {
	if err := ctx.Err(); err != nil {
		return "", err
	}
	home, err := privateHome()
	if err != nil {
		return "", errors.New("임시 로그인 폴더를 만들 수 없습니다.")
	}
	defer func() {
		if os.RemoveAll(home) != nil {
			token = ""
			err = &CleanupError{Home: home}
		}
	}()
	runErr := run(ctx, exe, home)
	if err := ctx.Err(); err != nil {
		return "", err
	}
	if runErr != nil {
		return "", errors.New("Codex 로그인에 실패했습니다.")
	}
	path := filepath.Join(home, "auth.json")
	if info, err := os.Lstat(path); err != nil || !info.Mode().IsRegular() {
		return "", errors.New("로그인 결과에서 인증 파일을 찾을 수 없습니다.")
	}
	token, err = provider.ReadCodexFile(path)
	if ctx.Err() != nil {
		return "", ctx.Err()
	}
	return token, err
}
