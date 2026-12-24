package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLinuxDesktopIntegration(t *testing.T) {
	bin := t.TempDir()
	t.Setenv("PATH", bin)
	t.Setenv("CODEX_HOME", filepath.Join(bin, "profile with spaces"))
	mock := func(name, script string) {
		t.Helper()
		if err := os.WriteFile(filepath.Join(bin, name), []byte("#!/bin/sh\n"+script+"\n"), 0700); err != nil {
			t.Fatal(err)
		}
	}
	if openDesktopURL(grantsPage) {
		t.Fatal("no opener installed in test PATH")
	}
	if _, err := selectCodexFile(t.Context()); err == nil {
		t.Fatal("missing picker should offer token entry")
	}
	t.Setenv("EXPECTED_URL", usagePages[0])
	mock("xdg-open", "exit 1")
	mock("gio", `test "$#" = 2 && test "$1" = open && test "$2" = "$EXPECTED_URL"`)
	if !openDesktopURL(usagePages[0]) {
		t.Fatal("gio fallback failed")
	}
	mock("kdialog", `printf '%s\n' "$CODEX_HOME/auth.json"`)
	if got, err := selectCodexFile(t.Context()); err != nil || got != filepath.Join(os.Getenv("CODEX_HOME"), "auth.json") {
		t.Fatalf("unexpected selection: %q, %v", got, err)
	}
	mock("zenity", "exit 1")
	if got, err := selectCodexFile(t.Context()); err != nil || got != "" {
		t.Fatalf("cancel must not launch a second picker: %q, %v", got, err)
	}
}
