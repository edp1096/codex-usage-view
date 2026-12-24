package main

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestVaultRefusesOrphanedHistory(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "usage.db")
	original := []byte("existing encrypted usage history")
	if err := os.WriteFile(path, original, 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := openVault(dir, "new-password", true); err == nil || !strings.Contains(err.Error(), "data 폴더") {
		t.Fatalf("missing recovery guidance: %v", err)
	}
	if _, err := os.Stat(filepath.Join(dir, "credentials.enc")); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("unexpected vault created: %v", err)
	}
	if got, err := os.ReadFile(path); err != nil || !bytes.Equal(got, original) {
		t.Fatal("orphaned history modified")
	}
}

func TestPortableVault(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "credentials.enc")
	read := func() []byte {
		t.Helper()
		data, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		return data
	}
	if _, err := openVault(dir, "", true); err == nil {
		t.Fatal("accepted empty password")
	}
	const password = "용도별 암호 테스트"
	v, err := openVault(dir, password, true)
	if err != nil {
		t.Fatal(err)
	}
	keys := [3]string{"fake-codex-access", "fake-go-key", "fake-goat-key"}
	v.Keys = keys
	if err = v.save(); err != nil {
		t.Fatal(err)
	}
	first := read()
	if err = v.save(); err != nil {
		t.Fatal(err)
	}
	saved := read()
	if bytes.Equal(first, saved) {
		t.Fatal("nonce reused")
	}
	for _, s := range append(keys[:], password) {
		if bytes.Contains(saved, []byte(s)) {
			t.Fatal("plaintext leaked")
		}
	}
	if _, err = openVault(dir, password, true); err == nil || !bytes.Equal(saved, read()) {
		t.Fatal("existing file overwritten")
	}
	if files, _ := os.ReadDir(dir); len(files) != 1 {
		t.Fatal("unexpected temporary files")
	}
	if _, err = openVault(dir, "wrong password", false); err == nil {
		t.Fatal("wrong password accepted")
	}
	if !bytes.Equal(saved, read()) {
		t.Fatal("file changed after failed unlock")
	}
	if _, err = v.unseal(saved[vaultHeaderSize:]); err == nil {
		t.Fatal("credentials decrypted as snapshot")
	}
	snapshot, err := v.seal([]byte("sensitive history"))
	if err != nil || bytes.Contains(snapshot, []byte("sensitive history")) {
		t.Fatal("snapshot encryption failed")
	}
	oldKey := v.key
	v.lock()
	if !bytes.Equal(oldKey, make([]byte, 32)) || v.Keys != [3]string{} {
		t.Fatal("lock did not clear vault")
	}
	if err = v.save(); !errors.Is(err, errVaultLocked) {
		t.Fatal("locked save")
	}
	if _, err = v.seal(nil); !errors.Is(err, errVaultLocked) {
		t.Fatal("locked seal")
	}
	if _, err = v.unseal(snapshot); !errors.Is(err, errVaultLocked) {
		t.Fatal("locked unseal")
	}

	copyDir := t.TempDir()
	if err = os.WriteFile(filepath.Join(copyDir, "credentials.enc"), saved, 0600); err != nil {
		t.Fatal(err)
	}
	copyVault, err := openVault(copyDir, password, false)
	if err != nil {
		t.Fatal(err)
	}
	defer copyVault.lock()
	if copyVault.Keys != keys {
		t.Fatal("keys changed after portable copy")
	}
	got, err := copyVault.unseal(snapshot)
	if err != nil || string(got) != "sensitive history" {
		t.Fatal("snapshot failed after copy")
	}
	snapshot[len(snapshot)-1] ^= 1
	if _, err = copyVault.unseal(snapshot); err == nil {
		t.Fatal("accepted tampered snapshot")
	}

	for _, i := range []int{0, vaultHeaderSize - 1, len(saved) - 1} {
		tampered := bytes.Clone(saved)
		tampered[i] ^= 1
		if err = os.WriteFile(path, tampered, 0600); err != nil {
			t.Fatal(err)
		}
		if _, err = openVault(dir, password, false); err == nil {
			t.Fatal("accepted tampered vault")
		}
	}
}
