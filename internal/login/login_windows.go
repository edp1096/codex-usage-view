// Package login launches a separately installed Codex client for explicit
// browser sign-in. It never reads the user's existing Codex configuration.
package login

import (
	"context"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"syscall"

	"golang.org/x/sys/windows"
)

func nativeCodex(path string) bool {
	if !filepath.IsAbs(path) || !strings.EqualFold(filepath.Base(path), "codex.exe") {
		return false
	}
	info, err := os.Stat(path)
	return err == nil && info.Mode().IsRegular()
}

// Find avoids exec.LookPath's implicit current-directory search on Windows.
// Never invoke a shell, npm, a .cmd shim, or an executable to probe its version.
func Find() (string, error) {
	var dirs []string
	if root := os.Getenv("LOCALAPPDATA"); filepath.IsAbs(root) {
		dirs = append(dirs, filepath.Join(root, "Programs", "OpenAI", "Codex", "bin"))
	}
	for _, dir := range filepath.SplitList(os.Getenv("PATH")) {
		if filepath.IsAbs(dir) {
			dirs = append(dirs, dir)
		}
	}
	if root := os.Getenv("APPDATA"); filepath.IsAbs(root) {
		dirs = append(dirs, filepath.Join(root, "npm"))
	}
	arch, target := "x64", "x86_64-pc-windows-msvc"
	if runtime.GOARCH == "arm64" {
		arch, target = "arm64", "aarch64-pc-windows-msvc"
	}
	for _, dir := range dirs {
		if path := filepath.Join(dir, "codex.exe"); nativeCodex(path) {
			return path, nil
		}
		// npm may hoist the platform package or nest it inside @openai/codex.
		modules := filepath.Join(dir, "node_modules", "@openai")
		pkg := "codex-win32-" + arch
		for _, rel := range []string{pkg, filepath.Join("codex", "node_modules", "@openai", pkg), "codex"} {
			path := filepath.Join(modules, rel, "vendor", target, "codex", "codex.exe")
			if nativeCodex(path) {
				return path, nil
			}
		}
	}
	return "", errors.New("설치된 codex.exe를 찾을 수 없습니다")
}

func loginEnv(home string) []string {
	// Keep the Windows user profile for default-browser integration. Only
	// pass OS paths and our private CODEX_HOME, never inherited provider keys.
	env := []string{"CODEX_HOME=" + home}
	for _, name := range []string{"SystemRoot", "WINDIR", "USERPROFILE", "APPDATA", "LOCALAPPDATA", "ProgramFiles", "ProgramFiles(x86)", "TEMP", "TMP"} {
		if value := os.Getenv(name); filepath.IsAbs(value) {
			env = append(env, name+"="+value)
		}
	}
	if root := os.Getenv("SystemRoot"); filepath.IsAbs(root) {
		system := filepath.Join(root, "System32")
		env = append(env, "PATH="+system+";"+root, "ComSpec="+filepath.Join(system, "cmd.exe"))
	}
	return env
}

// Run requires a private, empty directory supplied by the caller. The caller
// owns the temporary auth.json and must remove the directory after use.
func Run(ctx context.Context, exe, home string) error {
	if !nativeCodex(exe) {
		return errors.New("codex.exe 실행 경로를 확인하세요")
	}
	info, err := os.Lstat(home)
	if !filepath.IsAbs(home) || err != nil || !info.IsDir() || info.Mode()&os.ModeSymlink != 0 {
		return errors.New("로그인 전용 폴더를 확인하세요")
	}
	if entries, err := os.ReadDir(home); err != nil || len(entries) != 0 {
		return errors.New("로그인 전용 폴더가 비어 있지 않거나 읽을 수 없습니다")
	}
	cmd := exec.CommandContext(ctx, exe, "-c", `cli_auth_credentials_store="file"`, "login")
	cmd.Dir = home
	cmd.Env = loginEnv(home)
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true, CreationFlags: windows.CREATE_NO_WINDOW}
	// nil stdin, stdout and stderr connect to the null device. Login URLs,
	// codes and errors must not end up in parent output or application logs.
	if err := cmd.Run(); err != nil {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		return errors.New("Codex 로그인이 완료되지 않았습니다")
	}
	return nil
}
