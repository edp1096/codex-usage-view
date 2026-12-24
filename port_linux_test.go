package main

import (
	"bytes"
	"os"
	"path/filepath"
	"slices"
	"testing"
)

func TestLinuxVaultPermissionsAndReplacement(t *testing.T) {
	root := t.TempDir()
	path := filepath.Join(root, "credentials.enc")
	readPrivate := func() []byte {
		t.Helper()
		info, err := os.Lstat(path)
		if err != nil {
			t.Fatal(err)
		}
		if !info.Mode().IsRegular() || info.Mode().Perm() != 0600 {
			t.Fatalf("expected owner-only credentials, got %v", info.Mode())
		}
		data, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		return data
	}

	const password = "linux-test-password"
	v, err := openVault(root, password, true)
	if err != nil {
		t.Fatal(err)
	}
	defer v.lock()
	before := readPrivate()
	// A Linux save replaces an imported file even if its original mode was loose.
	if err := os.Chmod(path, 0644); err != nil {
		t.Fatal(err)
	}
	v.Keys = [3]string{"fixture-codex", "fixture-go", "fixture-command"}
	v.LocalCodex = true
	if err := v.save(); err != nil {
		t.Fatal(err)
	}
	after := readPrivate()
	if bytes.Equal(before, after) {
		t.Fatal("save did not replace the vault")
	}
	if duplicate, err := openVault(root, "second-password", true); err == nil {
		duplicate.lock()
		t.Fatal("duplicate vault creation succeeded")
	}
	if !bytes.Equal(after, readPrivate()) {
		t.Fatal("duplicate creation modified existing vault")
	}
	reopened, err := openVault(root, password, false)
	if err != nil {
		t.Fatal(err)
	}
	defer reopened.lock()
	if reopened.Keys != v.Keys || !reopened.LocalCodex {
		t.Fatal("reopened vault lost connection settings")
	}
}

func TestLinuxWorkspaceLock(t *testing.T) {
	root := t.TempDir()
	first, err := acquireLock(root)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if first != nil {
			first.Close()
		}
	})
	if duplicate, err := acquireLock(root); err == nil {
		duplicate.Close()
		t.Fatal("two app instances acquired the same workspace")
	}
	other, err := acquireLock(t.TempDir())
	if err != nil {
		t.Fatalf("independent workspace blocked: %v", err)
	}
	defer other.Close()
	if err := first.Close(); err != nil {
		t.Fatal(err)
	}
	first = nil
	reopened, err := acquireLock(root)
	if err != nil {
		t.Fatalf("closed lock blocked reopening: %v", err)
	}
	reopened.Close()
}

// Exercise layout calculations without connecting to X11, Wayland or D-Bus.
func TestLinuxServiceLayout(t *testing.T) {
	oldSession, oldPrefs, oldHeight, oldPage := session, prefs, height, page
	defer func() { session, prefs, height, page = oldSession, oldPrefs, oldHeight, oldPage }()
	session, page = nil, locked
	prefs.Height = 410
	if len(activeServices()) != 0 || requestedHeight() != 410 {
		t.Fatal("locked window did not restore its previous height")
	}
	session = &vault{}
	for _, tc := range []struct {
		ids  []int
		want int
	}{
		{nil, 320}, {[]int{0}, 320}, {[]int{1}, 320}, {[]int{2}, 320},
		{[]int{0, 1}, 382}, {[]int{0, 2}, 398}, {[]int{1, 2}, 430},
		{[]int{0, 1, 2}, 566},
	} {
		session.Keys = [3]string{}
		for _, i := range tc.ids {
			session.Keys[i] = "fixture"
		}
		if got := activeServices(); !slices.Equal(got, tc.ids) {
			t.Fatalf("services %v, want %v", got, tc.ids)
		}
		for _, screen := range []int{home, settings, signingIn, records, addService} {
			page = screen
			if got := requestedHeight(); got != tc.want {
				t.Fatalf("page %d services %v: height %d, want %d", page, tc.ids, got, tc.want)
			}
		}
		height = fitHeight(tc.want, 600, 144)
		if height != min(tc.want, 340) || dashboardMaxScroll() != tc.want-height {
			t.Fatalf("services %v: unexpected height %d, scroll %d", tc.ids, height, dashboardMaxScroll())
		}
	}
}
