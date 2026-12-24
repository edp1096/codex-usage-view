package main

import (
	"crypto/sha256"
	"database/sql"
	"encoding/json"
	"errors"
	"path/filepath"
	"time"

	_ "modernc.org/sqlite"
	"usageview/internal/provider"
)

type history struct{ db *sql.DB }

type sample struct {
	At     time.Time
	Report provider.Report
}

// Only the service slot and time are indexed in SQLite. The account digest
// stays inside the authenticated envelope along with the report.
type savedSample struct {
	Slot    int
	Account [sha256.Size]byte
	Sample  sample
}

const historyLifetime = 30 * 24 * time.Hour

func openHistory(dir string) (*history, error) {
	db, err := sql.Open("sqlite", filepath.Join(dir, "usage.db"))
	if err != nil {
		return nil, err
	}
	db.SetMaxOpenConns(1)
	if _, err = db.Exec(`
		PRAGMA busy_timeout = 2000;
		PRAGMA temp_store = MEMORY;
		CREATE TABLE IF NOT EXISTS samples (
			id INTEGER PRIMARY KEY,
			slot INTEGER NOT NULL,
			at_ns INTEGER NOT NULL,
			sealed BLOB NOT NULL
		);
		CREATE INDEX IF NOT EXISTS samples_slot_at ON samples(slot, at_ns, id);
		CREATE INDEX IF NOT EXISTS samples_at ON samples(at_ns);
	`); err == nil {
		_, err = db.Exec("DELETE FROM samples WHERE at_ns < ?", historyCutoff())
	}
	if err != nil {
		db.Close()
		return nil, err
	}
	return &history{db}, nil
}

func historyCutoff() int64 {
	return time.Now().Add(-historyLifetime).UnixNano()
}

func (h *history) close() { _ = h.db.Close() }

func historyAccount(v *vault, index int) ([sha256.Size]byte, error) {
	if v == nil || index < 0 || index >= len(v.Keys) || v.Keys[index] == "" {
		return [sha256.Size]byte{}, errors.New("이력 조회에 사용할 계정이 없습니다")
	}
	if index == 0 && v.codexHistory != [sha256.Size]byte{} {
		return v.codexHistory, nil
	}
	return sha256.Sum256([]byte(v.Keys[index])), nil
}

func (h *history) record(v *vault, index int, r provider.Report, at time.Time) error {
	account, err := historyAccount(v, index)
	if err != nil {
		return err
	}
	b, err := json.Marshal(savedSample{Slot: index, Account: account, Sample: sample{At: at, Report: r}})
	if err != nil {
		return err
	}
	defer clear(b)
	sealed, err := v.seal(b)
	if err != nil {
		return err
	}
	tx, err := h.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if _, err = tx.Exec("INSERT INTO samples(slot,at_ns,sealed) VALUES(?,?,?)", index, at.UnixNano(), sealed); err != nil {
		return err
	}
	if _, err = tx.Exec("DELETE FROM samples WHERE at_ns < ?", historyCutoff()); err != nil {
		return err
	}
	return tx.Commit()
}

func (h *history) recent(v *vault, index int) ([]sample, error) {
	account, err := historyAccount(v, index)
	if err != nil {
		return nil, err
	}
	// Apply the 50-row cap after filtering accounts, since a different key
	// may have generated more than 50 newer entries for the same service.
	rows, err := h.db.Query(`SELECT at_ns,sealed FROM samples
		WHERE slot=? AND at_ns BETWEEN ? AND ? ORDER BY at_ns DESC,id DESC`, index, historyCutoff(), time.Now().UnixNano())
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []sample
	for len(out) < 50 && rows.Next() {
		var ns int64
		var sealed []byte
		if err := rows.Scan(&ns, &sealed); err != nil {
			return nil, err
		}
		b, err := v.unseal(sealed)
		if err != nil {
			return nil, err
		}
		var item savedSample
		err = json.Unmarshal(b, &item)
		clear(b)
		if err != nil || item.Slot != index || item.Sample.At.UnixNano() != ns {
			return nil, errors.New("사용량 이력이 손상되었습니다")
		}
		if item.Account == account {
			out = append(out, item.Sample)
		}
	}
	return out, rows.Err()
}
