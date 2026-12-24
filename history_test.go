package main

import (
	"bytes"
	"crypto/sha256"
	"os"
	"path/filepath"
	"testing"
	"time"

	"usageview/internal/provider"
)

func TestHistoryPortable(t *testing.T) {
	dir := t.TempDir()
	const password = "test-history-only"
	const key = "fixture-api-key-12345"
	const plan = "fixture-plan-name"
	v, err := openVault(dir, password, true)
	if err != nil {
		t.Fatal(err)
	}
	v.Keys[0] = key
	if err = v.save(); err != nil {
		t.Fatal(err)
	}
	h, err := openHistory(dir)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { h.close(); v.lock() }()
	now := time.Now().UTC()
	add := func(slot int, at time.Time) {
		t.Helper()
		r := provider.Report{Plan: plan, Windows: []provider.Window{{Label: "월간", Used: 22.5, Reset: now.Add(time.Hour)}}}
		if err := h.record(v, slot, r, at); err != nil {
			t.Fatal(err)
		}
	}
	add(0, now.Add(-31*24*time.Hour))
	var count int
	if err := h.db.QueryRow("SELECT count(*) FROM samples").Scan(&count); err != nil || count != 0 {
		t.Fatalf("retained expired row: %d, %v", count, err)
	}
	add(0, now.Add(-time.Hour))
	add(0, now.Add(24*time.Hour)) // simulated clock correction
	v.Keys[1] = key
	add(1, now)
	v.Keys[0] = "different-fixture"
	for i := 0; i < 51; i++ {
		add(0, now.Add(-time.Duration(i)*time.Second))
	}
	entries, err := h.recent(v, 0)
	if err != nil || len(entries) != 50 || !entries[0].At.Equal(now) || !entries[49].At.Equal(now.Add(-49*time.Second)) {
		t.Fatalf("latest 50 samples: %d, %v", len(entries), err)
	}
	h.close()
	v.lock()
	b, err := os.ReadFile(filepath.Join(dir, "usage.db"))
	if err != nil {
		t.Fatal(err)
	}
	digest := sha256.Sum256([]byte(key))
	if bytes.Contains(b, []byte(plan)) || bytes.Contains(b, []byte(key)) || bytes.Contains(b, digest[:]) {
		t.Fatal("plaintext account or usage in SQLite")
	}
	reopened, err := openVault(dir, password, false)
	if err != nil {
		t.Fatal(err)
	}
	v = reopened
	h2, err := openHistory(dir)
	if err != nil {
		t.Fatal(err)
	}
	h = h2
	entries, err = h.recent(v, 0)
	if err != nil || len(entries) != 1 || !entries[0].At.Equal(now.Add(-time.Hour)) || entries[0].Report.Plan != plan || len(entries[0].Report.Windows) != 1 || entries[0].Report.Windows[0].Used != 22.5 {
		t.Fatalf("account isolation: %+v, %v", entries, err)
	}
	if _, err = h.db.Exec("UPDATE samples SET sealed=zeroblob(length(sealed)) WHERE slot=0"); err != nil {
		t.Fatal(err)
	}
	if _, err = h.recent(v, 0); err == nil {
		t.Fatal("accepted corrupted history")
	}
}
