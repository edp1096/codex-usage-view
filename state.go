package main

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"time"

	"usageview/internal/provider"
)

const (
	locked = iota
	home
	settings
	records
	signingIn
	addService
)

type status struct {
	sample
	busy    bool
	problem string
}
type result struct {
	updated string
	index   int
	ticket  int
	report  provider.Report
	err     error
}

var (
	codexSource                string // Explicit file selection lasts only until lock or exit.
	page, slot, offset, ticket int
	session                    *vault
	db                         *history
	creating                   bool
	note, warning              string
	states                     [3]status
	samples                    []sample
	next                       time.Time
	cancel                     [3]context.CancelFunc
	active                     [3]int
	results                    = make(chan result, 12)
	fetch                      = [3]func(context.Context, string) (provider.Report, error){provider.Codex, provider.OpenCode, provider.Command}
)

func shutdown() {
	abortLogin()
	codexSource = ""
	ticket++
	for i, c := range cancel {
		if c != nil {
			c()
			cancel[i] = nil
		}
		active[i] = 0
	}
	if session != nil {
		session.lock()
		session = nil
	}
	if db != nil {
		db.close()
		db = nil
	}
	states = [3]status{}
	samples = nil
	warning = ""
}
func showLock() {
	dashboardScroll = 0
	shutdown()
	page = locked
	note = ""
	_, e := os.Stat(filepath.Join(dir, "credentials.enc"))
	creating = os.IsNotExist(e)
	if creating {
		fields(2)
	} else {
		fields(1)
	}
}
func back() {
	if session == nil {
		return
	}
	if page == signingIn {
		abortLogin()
	}
	page = home
	note = ""
	samples = nil
	fields(0)
}
func setup(i int) {
	if i == 0 {
		detectLogin()
	}
	slot = i
	page = settings
	note = ""
	fields(1)
}
func saveKey(s string) {
	var e error
	if slot == 0 {
		e = session.replaceCodex(s, false)
	} else {
		prev := session.Keys[slot]
		session.Keys[slot] = s
		e = session.save()
		if e != nil {
			session.Keys[slot] = prev
		}
	}
	if e != nil {
		note = e.Error()
		return
	}
	states[slot] = status{}
	if slot == 0 {
		codexSource = ""
	}
	back()
	startPoll(slot)
}
func removeKey() {
	selected := slot
	confirm("저장한 인증 정보를 삭제할까요?", func() {
		if page == settings && slot == selected && session != nil {
			saveKey("")
		}
	})
}
func submit() {
	defer refreshView()
	switch page {
	case locked:
		pw := field(0)
		if creating && field(1) != pw {
			note = "두 비밀번호가 다릅니다."
			return
		}
		v, e := openVault(dir, pw, creating)
		if e != nil {
			note = e.Error()
			return
		}
		session = v
		detectLogin()
		if v.LocalCodex && v.Keys[0] != "" {
			codexSource = localAuthPath
		}
		db, e = openHistory(dir)
		if e != nil {
			warning = "이력 저장소 열기 실패"
		}
		back()
		poll()
	case settings:
		s := strings.TrimSpace(field(0))
		if s == "" || strings.ContainsAny(s, " \t\r\n") {
			note = "공백 없이 인증 값을 입력하세요."
			return
		}
		if slot == 0 && strings.HasPrefix(s, "sk-") {
			note = "일반 OpenAI API 키로는 구독을 조회할 수 없습니다."
			return
		}
		if slot == 0 {
			if err := provider.CheckCodexToken(s); err != nil {
				note = err.Error()
				return
			}
		}
		if slot == 0 {
			verifyCodex(s, "")
			return
		}
		saveKey(s)
	case home:
		poll()
	}
}
func poll() {
	for _, s := range states {
		if s.busy {
			return
		}
	}
	startPoll(-1)
}
func startPoll(only int) {
	if session == nil {
		return
	}
	ticket++
	if only < 0 {
		next = time.Now().Add(5 * time.Minute)
	}
	for i, key := range session.Keys {
		if only >= 0 && only != i {
			continue
		}
		if cancel[i] != nil {
			cancel[i]()
			cancel[i] = nil
		}
		active[i] = ticket
		if key == "" {
			continue
		}
		ctx, c := context.WithCancel(context.Background())
		cancel[i] = c
		states[i].busy = true
		notify, query := pollNotifier(), fetch[i]
		source := codexSource
		go func(id int) {
			var updated string
			if i == 0 && source != "" {
				if fresh, err := provider.ReadCodexFile(source); err == nil && provider.CanUpdateCodex(key, fresh) {
					updated = fresh
				}
			}
			selected := key
			if updated != "" {
				selected = updated
			}
			r, e := query(ctx, selected)
			if updated != "" && provider.IsAccessDenied(e) && ctx.Err() == nil {
				updated = ""
				r, e = query(ctx, key)
			}
			if ctx.Err() != nil {
				return
			}
			select {
			case <-ctx.Done():
				return
			case results <- result{updated: updated, index: i, ticket: id, report: r, err: e}:
				notify()
			}
		}(ticket)
	}
}
func receive() {
	for {
		select {
		case r := <-results:
			if session == nil || r.ticket != active[r.index] {
				continue
			}
			st := status{}
			if r.err != nil {
				st.problem = r.err.Error()
			} else {
				if r.index == 0 && r.updated != "" && provider.SameCodexLogin(session.Keys[0], r.updated) {
					if err := session.replaceCodex(r.updated, session.LocalCodex); err != nil {
						warning = "갱신된 토큰 저장 실패"
					}
				}
				applyReport(r.index, r.report)
				continue
			}
			states[r.index] = st
		default:
			refreshView()
			return
		}
	}
}
func applyReport(i int, r provider.Report) {
	at := time.Now()
	states[i] = status{sample: sample{at, r}}
	if db != nil && db.record(session, i, r, at) != nil {
		warning = "이력 저장 실패"
	}
}
func historyView(i int) {
	if db == nil {
		return
	}
	s, e := db.recent(session, i)
	if e != nil {
		warning = "이력 읽기 실패"
		return
	}
	samples = s
	page = records
	slot = i
	offset = 0
	fields(0)
}
