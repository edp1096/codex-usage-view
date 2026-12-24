package login

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"
)

// A copy of this test binary acts as codex.exe in the runner tests.
func TestMain(m *testing.M) {
	if !strings.EqualFold(filepath.Base(os.Args[0]), "codex.exe") {
		os.Exit(m.Run())
	}
	if len(os.Args) != 4 || os.Args[1] != "-c" || os.Args[2] != `cli_auth_credentials_store="file"` || os.Args[3] != "login" {
		os.Exit(2)
	}
	wd, err := os.Getwd()
	if err != nil || !strings.EqualFold(wd, os.Getenv("CODEX_HOME")) {
		os.Exit(3)
	}
	for _, name := range []string{"OPENAI_API_KEY", "CODEX_API_KEY", "COMMAND_CODE_API_KEY", "OPENCODE_API_KEY", "OTHER_SECRET"} {
		if _, ok := os.LookupEnv(name); ok {
			os.Exit(4)
		}
	}
	if err := os.WriteFile("started", []byte("ok"), 0600); err != nil {
		os.Exit(5)
	}
	switch filepath.Base(wd) {
	case "wait":
		time.Sleep(15 * time.Second)
	case "failure":
		fmt.Fprintln(os.Stderr, "fake-private-message")
		fmt.Println("fake-private-message")
		os.Exit(6)
	}
	os.Exit(0)
}

func TestFind(t *testing.T) {
	root := t.TempDir()
	t.Setenv("LOCALAPPDATA", root)
	t.Setenv("APPDATA", root)
	t.Setenv("PATH", `.;bin;"`+filepath.Join(root, "path with spaces")+`"`)
	t.Chdir(root)
	place := func(path string) string {
		t.Helper()
		if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
			t.Fatal(err)
		}
		// Not executable. Discovery must never run these.
		if err := os.WriteFile(path, nil, 0600); err != nil {
			t.Fatal(err)
		}
		return path
	}
	place("codex.exe")
	place(filepath.Join("bin", "codex.exe"))
	place(filepath.Join(root, "path with spaces", "codex.cmd"))
	if _, err := Find(); err == nil {
		t.Fatal("accepted current directory, relative PATH or shell shim")
	}
	check := func(want string) {
		t.Helper()
		if got, err := Find(); got != want || err != nil {
			t.Fatalf("Find()=%q, %v; want %q", got, err, want)
		}
	}
	arch, target := "x64", "x86_64-pc-windows-msvc"
	if runtime.GOARCH == "arm64" {
		arch, target = "arm64", "aarch64-pc-windows-msvc"
	}
	check(place(filepath.Join(root, "npm", "node_modules", "@openai", "codex", "node_modules", "@openai", "codex-win32-"+arch, "vendor", target, "codex", "codex.exe")))
	check(place(filepath.Join(root, "path with spaces", "codex.exe")))
	check(place(filepath.Join(root, "Programs", "OpenAI", "Codex", "bin", "codex.exe")))
}

func TestRun(t *testing.T) {
	root := t.TempDir()
	self, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	b, err := os.ReadFile(self)
	if err != nil {
		t.Fatal(err)
	}
	exe := filepath.Join(root, "codex.exe")
	if err := os.WriteFile(exe, b, 0700); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"CODEX_HOME", "OPENAI_API_KEY", "CODEX_API_KEY", "COMMAND_CODE_API_KEY", "OPENCODE_API_KEY", "OTHER_SECRET"} {
		t.Setenv(name, "test-value")
	}
	newHome := func(name string) string {
		t.Helper()
		home := filepath.Join(root, name)
		if err := os.Mkdir(home, 0700); err != nil {
			t.Fatal(err)
		}
		return home
	}
	home := newHome("로그인 테스트")
	if err := Run(t.Context(), exe, home); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(home, "started")); err != nil {
		t.Fatal(err)
	}
	if Run(t.Context(), exe, home) == nil {
		t.Fatal("accepted nonempty directory")
	}
	if Run(t.Context(), "codex.exe", newHome("relative")) == nil {
		t.Fatal("accepted relative command")
	}
	if Run(t.Context(), exe, filepath.Join(root, "missing")) == nil {
		t.Fatal("accepted missing home")
	}
	if err := Run(t.Context(), exe, newHome("failure")); err == nil || strings.Contains(err.Error(), "fake-private-message") {
		t.Fatalf("unexpected error: %v", err)
	}
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	home = newHome("wait")
	done := make(chan error, 1)
	go func() { done <- Run(ctx, exe, home) }()
	deadline := time.Now().Add(5 * time.Second)
	for {
		if _, err := os.Stat(filepath.Join(home, "started")); err == nil {
			break
		}
		if time.Now().After(deadline) {
			t.Fatal("helper never started")
		}
		time.Sleep(10 * time.Millisecond)
	}
	cancel()
	select {
	case err := <-done:
		if !errors.Is(err, context.Canceled) {
			t.Fatalf("cancellation: %v", err)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("login did not terminate")
	}
}
