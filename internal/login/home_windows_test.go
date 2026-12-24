package login

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"golang.org/x/sys/windows"
)

func TestLoginCleanupError(t *testing.T) {
	root := t.TempDir()
	t.Setenv("TMP", root)
	t.Setenv("TEMP", root)
	t.Setenv("CODEX_HOME", root)
	token, err := LoginToken(t.Context(), "fake.exe", func(_ context.Context, _, home string) error {
		path := filepath.Join(home, "auth.json")
		if err := os.WriteFile(path, []byte(fakeLogin), 0600); err != nil {
			t.Fatal(err)
		}
		p, err := windows.UTF16PtrFromString(path)
		if err != nil {
			t.Fatal(err)
		}
		h, err := windows.CreateFile(p, windows.GENERIC_READ, windows.FILE_SHARE_READ, nil, windows.OPEN_EXISTING, 0, 0)
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { windows.CloseHandle(h) })
		return nil
	})
	if token != "" || err == nil || !strings.Contains(err.Error(), "삭제 실패") {
		t.Fatal("expected cleanup error without a token")
	}
}
