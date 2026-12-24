package login

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestFindLinux(t *testing.T) {
	root := t.TempDir()
	t.Chdir(root)
	if err := os.WriteFile("codex", nil, 0700); err != nil {
		t.Fatal(err)
	}
	bin := t.TempDir()
	exe := filepath.Join(bin, "codex")
	if err := os.WriteFile(exe, nil, 0600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", ".::"+bin)
	if _, err := Find(); err == nil {
		t.Fatal("accepted a relative or non-executable lookup")
	}
	if err := os.Chmod(exe, 0700); err != nil {
		t.Fatal(err)
	}
	if got, err := Find(); err != nil || got != exe {
		t.Fatalf("Find() = %q, %v", got, err)
	}
}

func TestIsolatedLinuxLogin(t *testing.T) {
	root := t.TempDir()
	t.Setenv("TMPDIR", root)
	t.Setenv("CODEX_HOME", t.TempDir())
	t.Setenv("OPENAI_API_KEY", "fake")
	t.Setenv("OTHER_SECRET", "fake")
	exe := filepath.Join(t.TempDir(), "codex")
	const script = `#!/bin/sh
set -eu
test "$#" = 3
test "$1" = "-c"
test "$2" = 'cli_auth_credentials_store="file"'
test "$3" = login
test "$PWD" = "$CODEX_HOME"
test -z "${OPENAI_API_KEY-}${OTHER_SECRET-}"
printf '%s' '{"tokens":{"access_token":"example","refresh_token":"discard"}}' > auth.json
`
	if err := os.WriteFile(exe, []byte(script), 0700); err != nil {
		t.Fatal(err)
	}
	key, err := LoginToken(t.Context(), exe, func(ctx context.Context, exe, home string) error {
		if info, e := os.Stat(home); e != nil || info.Mode().Perm() != 0700 {
			t.Fatal("temporary login folder is not private")
		}
		return Run(ctx, exe, home)
	})
	if err != nil || key != "example" {
		t.Fatalf("isolated login failed: %v", err)
	}
	if err := os.WriteFile(exe, []byte("#!/bin/sh\nexec sleep 20\n"), 0700); err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(t.Context(), 200*time.Millisecond)
	defer cancel()
	if _, err := LoginToken(ctx, exe, Run); !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("expected timeout, got %v", err)
	}
	if files, err := os.ReadDir(root); err != nil || len(files) != 0 {
		t.Fatal("temporary login files remain")
	}
}
