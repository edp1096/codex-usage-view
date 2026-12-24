package login

import (
	"context"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"syscall"
)

// Existing credentials stay outside the new, owner-only login directory.
func privateHome() (string, error) {
	parent, err := filepath.Abs(os.TempDir())
	if err != nil {
		return "", err
	}
	return os.MkdirTemp(parent, "CodexUsageView-")
}

func executable(path string) bool {
	if !filepath.IsAbs(path) || filepath.Base(path) != "codex" {
		return false
	}
	info, err := os.Stat(path)
	return err == nil && info.Mode().IsRegular() && info.Mode().Perm()&0111 != 0
}

// Only search absolute PATH entries. Discovery never invokes a command.
func Find() (string, error) {
	for _, dir := range filepath.SplitList(os.Getenv("PATH")) {
		path := filepath.Join(dir, "codex")
		if executable(path) {
			return path, nil
		}
	}
	return "", errors.New("설치된 Codex를 찾을 수 없습니다")
}

// Preserve desktop integration and the selected CLI's directory (e.g. node),
// without passing API keys or inheriting relative PATH entries.
func loginEnv(exe, home string) []string {
	env := []string{"CODEX_HOME=" + home, "PATH=" + filepath.Dir(exe) + ":/usr/local/bin:/usr/bin:/bin"}
	for _, key := range []string{
		"HOME", "USER", "LANG", "LC_ALL", "DISPLAY", "WAYLAND_DISPLAY", "XAUTHORITY",
		"DBUS_SESSION_BUS_ADDRESS", "XDG_RUNTIME_DIR", "XDG_CURRENT_DESKTOP", "XDG_SESSION_TYPE",
		"XDG_CONFIG_HOME", "XDG_DATA_HOME", "XDG_DATA_DIRS", "SSL_CERT_FILE", "SSL_CERT_DIR",
	} {
		if v := os.Getenv(key); v != "" {
			env = append(env, key+"="+v)
		}
	}
	return env
}

func Run(ctx context.Context, exe, home string) error {
	if !executable(exe) {
		return errors.New("Codex 실행 경로를 확인하세요")
	}
	info, err := os.Lstat(home)
	if err != nil || !filepath.IsAbs(home) || !info.IsDir() || info.Mode().Perm()&0077 != 0 {
		return errors.New("로그인 전용 폴더를 확인하세요")
	}
	if entries, err := os.ReadDir(home); err != nil || len(entries) != 0 {
		return errors.New("로그인 전용 폴더가 비어 있지 않거나 읽을 수 없습니다")
	}
	cmd := exec.CommandContext(ctx, exe, "-c", `cli_auth_credentials_store="file"`, "login")
	cmd.Dir, cmd.Env = home, loginEnv(exe, home)
	// The npm wrapper can spawn a native child. Stop both before cleanup.
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	cmd.Cancel = func() error { return syscall.Kill(-cmd.Process.Pid, syscall.SIGKILL) }
	if err := cmd.Run(); err != nil {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		return errors.New("Codex 로그인이 완료되지 않았습니다")
	}
	return nil
}
