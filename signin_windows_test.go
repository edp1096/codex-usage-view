package main

import (
	"context"
	"encoding/base64"
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"testing"
	"time"
	"usageview/internal/provider"
)

// Simulate a preinstalled native CLI. No browser or real credentials are used.
func TestMain(m *testing.M) {
	if filepath.Base(os.Args[0]) != "codex.exe" {
		os.Exit(m.Run())
	}
	home := os.Getenv("CODEX_HOME")
	dir, err := os.Getwd()
	if err != nil || dir != home || len(os.Args) != 4 || os.Args[3] != "login" {
		os.Exit(2)
	}
	if os.WriteFile(filepath.Join(home, "auth.json"), []byte(`{"tokens":{"access_token":"test-browser","refresh_token":"never-persist"}}`), 0600) != nil {
		os.Exit(3)
	}
	os.Exit(0)
}

func TestSignIn(t *testing.T) {
	runtime.LockOSThread()
	root := t.TempDir()
	dir = t.TempDir()
	t.Setenv("LOCALAPPDATA", root)
	t.Setenv("CODEX_HOME", root)
	t.Setenv("APPDATA", root)
	t.Setenv("PATH", "")
	exe := filepath.Join(root, "Programs", "OpenAI", "Codex", "bin", "codex.exe")
	me, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	content, err := os.ReadFile(me)
	if err != nil {
		t.Fatal(err)
	}
	if os.MkdirAll(filepath.Dir(exe), 0700) != nil || os.WriteFile(exe, content, 0700) != nil {
		t.Fatal("helper setup")
	}
	token := "h." + base64.RawURLEncoding.EncodeToString([]byte(`{"sub":"me","chatgpt_account_id":"ws"}`)) + ".sig"
	local := filepath.Join(root, "auth.json")
	initial := `{"tokens":{"access_token":"` + token + `"}}`
	if err := os.WriteFile(local, []byte(initial), 0600); err != nil {
		t.Fatal(err)
	}
	old := fetch[0]
	defer func() { fetch[0] = old }()
	fetch[0] = func(ctx context.Context, key string) (provider.Report, error) {
		if key == "reject" {
			return provider.Report{}, errors.New("denied")
		}
		return provider.Report{Plan: "test"}, nil
	}
	launch(func() {
		v, e := openVault(dir, "1", true)
		if e != nil {
			t.Fatal(e)
		}
		session = v
		detectLogin()
		back()
		if !hasLocalAuth || !availableLogin {
			t.Fatal("discovery")
		}
		finish := func() {
			t.Helper()
			paint()
			deadline := time.Now().Add(5 * time.Second)
			for loginBusy {
				if time.Now().After(deadline) {
					t.Fatal("login stalled")
				}
				time.Sleep(time.Millisecond)
				receiveLogin()
			}
			paint()
		}
		useLocalAuth()
		finish()
		if page != home || session.Keys[0] != token || !session.LocalCodex || codexSource != local {
			t.Fatalf("existing connection failed: %s", loginNote)
		}
		verifyCodex("reject", "")
		finish()
		if session.Keys[0] != token || !session.LocalCodex || page != signingIn || loginNote == "" {
			t.Fatal("failed login modified account")
		}
		stopLogin()
		beginLogin()
		finish()
		if session.Keys[0] != "test-browser" || page != home || session.LocalCodex || codexSource != "" {
			t.Fatalf("browser login failed: %s", loginNote)
		}
		if b, e := os.ReadFile(local); e != nil || string(b) != initial {
			t.Fatal("original login changed")
		}
		if err := os.Remove(exe); err != nil {
			t.Fatal(err)
		}
		beginLogin()
		if page != settings || availableLogin || note == "" {
			t.Fatal("missing CLI fallback")
		}
		launchSignIn("", "", false, func(ctx context.Context) (string, error) { <-ctx.Done(); return "late", nil })
		stopLogin()
		loginWorkers.Wait()
		receiveLogin()
		if session.Keys[0] != "test-browser" || loginBusy || page != home {
			t.Fatal("cancel failed")
		}
		verifyCodex("late", "")
		loginWorkers.Wait()
		showLock()
		receiveLogin()
		if session != nil || page != locked || loginBusy {
			t.Fatal("lock failed")
		}
		persisted, e := openVault(dir, "1", false)
		if e != nil {
			t.Fatal(e)
		}
		defer persisted.lock()
		if persisted.Keys[0] != "test-browser" || persisted.LocalCodex {
			t.Fatal("stale login committed")
		}
	})
}
