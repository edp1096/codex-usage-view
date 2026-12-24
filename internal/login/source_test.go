package login

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestExisting(t *testing.T) {
	root := t.TempDir()
	t.Setenv("HOME", root)
	t.Setenv("USERPROFILE", root)
	t.Setenv("CODEX_HOME", "")
	defaultDir := filepath.Join(root, ".codex")
	if err := os.Mkdir(defaultDir, 0700); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(defaultDir, "auth.json")
	if err := os.WriteFile(path, []byte("invalid data"), 0600); err != nil {
		t.Fatal(err)
	}
	if Existing() != path {
		t.Fatal("expected default file without content inspection")
	}
	t.Chdir(root)
	t.Setenv("CODEX_HOME", "custom")
	if Existing() != "" {
		t.Fatal("used default when custom path was missing")
	}
	path = filepath.Join(root, "custom", "auth.json")
	if err := os.MkdirAll(path, 0700); err != nil {
		t.Fatal(err)
	}
	if Existing() != "" {
		t.Fatal("accepted a directory")
	}
	if err := os.Remove(path); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, nil, 0600); err != nil || Existing() != path {
		t.Fatalf("expected absolute custom file: %v", err)
	}
}

const fakeLogin = `{"tokens":{"access_token":"example","refresh_token":"do-not-copy"}}`

func TestLoginToken(t *testing.T) {
	root, existing := t.TempDir(), t.TempDir()
	t.Setenv("TMPDIR", root)
	t.Setenv("TMP", root)
	t.Setenv("TEMP", root)
	t.Setenv("CODEX_HOME", existing)
	path := filepath.Join(existing, "auth.json")
	if err := os.WriteFile(path, []byte("preserve"), 0600); err != nil {
		t.Fatal(err)
	}
	seen := make(map[string]bool)
	for _, mode := range []string{"ok", "partial", "error", "cancel", "missing"} {
		t.Run(mode, func(t *testing.T) {
			ctx, cancel := context.WithCancel(t.Context())
			defer cancel()
			var created string
			got, err := LoginToken(ctx, "fake.exe", func(c context.Context, exe, home string) error {
				if exe != "fake.exe" || c != ctx || filepath.Dir(home) != root || seen[home] || os.Getenv("CODEX_HOME") != existing {
					t.Fatal("runner was not isolated")
				}
				created = home
				seen[home] = true
				if mode == "missing" {
					return nil
				}
				body := fakeLogin
				if mode == "partial" {
					body = "{"
				}
				if err := os.WriteFile(filepath.Join(home, "auth.json"), []byte(body), 0600); err != nil {
					t.Fatal(err)
				}
				if mode == "error" {
					return errors.New("sensitive stdout")
				}
				if mode == "cancel" {
					cancel()
				}
				return nil
			})
			if mode == "ok" {
				if got != "example" || err != nil {
					t.Fatalf("failed import: %v", err)
				}
			} else if got != "" || err == nil || strings.Contains(err.Error(), "sensitive") {
				t.Fatal("failed login returned sensitive data")
			}
			if _, err := os.Stat(created); created == "" || !os.IsNotExist(err) {
				t.Fatal("temporary home not cleaned up")
			}
			if b, err := os.ReadFile(path); err != nil || string(b) != "preserve" {
				t.Fatal("existing login modified")
			}
		})
	}
}
