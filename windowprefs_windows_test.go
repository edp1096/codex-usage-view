package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

func TestWindowPrefs(t *testing.T) {
	old := dir
	dir = t.TempDir()
	defer func() { dir = old }()
	if got := loadWindowPrefs(); got != (windowPrefs{}) {
		t.Fatalf("missing file: %+v", got)
	}
	path := filepath.Join(dir, "window.json")
	if err := os.WriteFile(path, []byte(`{"alwaysOnTop":true,"snap":"invalid"}`), 0600); err != nil {
		t.Fatal(err)
	}
	if got := loadWindowPrefs(); got != (windowPrefs{}) {
		t.Fatalf("invalid file: %+v", got)
	}
	for _, want := range []windowPrefs{{AlwaysOnTop: true}, {Snap: true}, {AlwaysOnTop: true, Snap: true, Height: 398}, {}} {
		if err := saveWindowPrefs(want); err != nil {
			t.Fatal(err)
		}
		if got := loadWindowPrefs(); got != want {
			t.Fatalf("got %+v, want %+v", got, want)
		}
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var fields map[string]bool
	if err := json.Unmarshal(data, &fields); err != nil || len(fields) != 2 {
		t.Fatalf("unexpected settings: %s", data)
	}
	dir = path // A file cannot be used as a settings directory.
	if err := saveWindowPrefs(windowPrefs{}); err == nil {
		t.Fatal("missing write error")
	}
}
