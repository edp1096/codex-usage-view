package main

import (
	"context"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"usageview/internal/provider"
)

// Use a desktop opener directly. Do not interpret URLs as shell commands.
func launchBrowser(url string) {
	go func() {
		if !openDesktopURL(url) {
			postUI(func() { alert("브라우저에서 " + url + " 를 열어 주세요.") })
		}
	}()
}

func openDesktopURL(url string) bool {
	for _, args := range [][]string{{"xdg-open", url}, {"gio", "open", url}} {
		if err := exec.Command(args[0], args[1:]...).Run(); err == nil {
			return true
		}
	}
	return false
}

func selectCodexFile(ctx context.Context) (string, error) {
	root := os.Getenv("CODEX_HOME")
	if root == "" {
		home, _ := os.UserHomeDir()
		root = filepath.Join(home, ".codex")
	}
	initial := filepath.Join(root, "auth.json")
	const title = "Codex 로그인 파일 선택"
	for _, args := range [][]string{
		{"zenity", "--file-selection", "--title=" + title, "--filename=" + initial},
		{"kdialog", "--title", title, "--getopenfilename", initial, "*.json"},
	} {
		path, err := exec.LookPath(args[0])
		if err != nil || !filepath.IsAbs(path) {
			continue
		}
		out, err := exec.CommandContext(ctx, path, args[1:]...).Output()
		var exit *exec.ExitError
		if errors.As(err, &exit) && exit.ExitCode() == 1 {
			return "", nil // User cancelled.
		}
		if err == nil {
			selected := strings.TrimSuffix(string(out), "\n")
			if filepath.IsAbs(selected) {
				return selected, nil
			}
		}
	}
	return "", errors.New("파일 선택기를 열 수 없습니다. 액세스 토큰을 직접 입력하세요.")
}

var pickerOpen bool

func chooseCodex() {
	if pickerOpen || session == nil || page != settings || slot != 0 {
		return
	}
	owner := session
	stillOpen := func() bool { return session == owner && page == settings && slot == 0 }
	pickerOpen = true
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 3*time.Minute)
		defer cancel()
		path, err := selectCodexFile(ctx)
		postUI(func() {
			pickerOpen = false
			if !stillOpen() {
				return
			}
			if err != nil {
				note = err.Error()
				refreshView()
				return
			}
			if path == "" {
				return
			}
			confirm("이 파일의 액세스 토큰으로 사용량을 확인한 뒤 기존 연결을 교체할까요? 잠금 또는 종료 전까지 같은 계정의 새 토큰을 확인합니다.\n\n"+path, func() {
				if !stillOpen() {
					return
				}
				launchSignIn("인증 파일로 사용량을 확인하고 있습니다.", path, false, func(context.Context) (string, error) {
					if info, err := os.Stat(path); err != nil || !info.Mode().IsRegular() {
						return "", errors.New("일반 인증 파일을 선택하세요.")
					}
					return provider.ReadCodexFile(path)
				})
			})
		})
	}()
}
