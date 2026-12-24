package main

import (
	"encoding/json"
	"os"
	"path/filepath"
)

type windowPrefs struct {
	Height      int  `json:"height,omitempty"`
	AlwaysOnTop bool `json:"alwaysOnTop"`
	Snap        bool `json:"snap"`
}

func loadWindowPrefs() windowPrefs {
	var p windowPrefs
	data, err := os.ReadFile(filepath.Join(dir, "window.json"))
	if err != nil || json.Unmarshal(data, &p) != nil {
		return windowPrefs{}
	}
	return p
}

func saveWindowPrefs(p windowPrefs) error {
	data, err := json.Marshal(p)
	if err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(dir, "window.json"), data, 0600)
}
