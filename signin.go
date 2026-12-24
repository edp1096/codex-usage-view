package main

import (
	"context"
	"errors"
	"sync"
	"time"

	"usageview/internal/login"
	"usageview/internal/provider"
)

const loginTimeout = 3 * time.Minute

type signInResult struct {
	key, source string
	local       bool
	report      provider.Report
	err         error
}

// The UI thread owns the current attempt. A cancelled worker can only write to
// its own detached mailbox, never to a later login or a reopened vault.
var (
	availableLogin, hasLocalAuth, loginBusy bool
	localAuthPath, loginNote                string
	loginCancel                             context.CancelFunc
	inbox                                   chan signInResult
	loginWorkers                            sync.WaitGroup
	cleanupMu                               sync.Mutex
	cleanupWarnings                         []string
)

// Cleanup failures may outlive a cancelled attempt or a closing window.
func warnCleanup() {
	cleanupMu.Lock()
	warnings := cleanupWarnings
	cleanupWarnings = nil
	cleanupMu.Unlock()
	for _, msg := range warnings {
		alert(msg)
	}
}

func detectLogin() {
	_, e := login.Find()
	availableLogin = e == nil
	localAuthPath = login.Existing()
	hasLocalAuth = localAuthPath != ""
}

func abortLogin() {
	if loginCancel != nil {
		loginCancel()
		loginCancel = nil
	}
	inbox = nil
	loginBusy = false
	loginNote = ""
}
func stopLogin() { back() }

func useLocalAuth() {
	if session == nil || loginBusy {
		return
	}
	detectLogin()
	p := localAuthPath
	if p == "" {
		setup(0)
		note = "이 PC에 Codex 로그인 파일이 없습니다."
		return
	}
	launchSignIn("이 PC의 Codex 로그인으로 사용량을 확인하고 있습니다.", p, true, func(context.Context) (string, error) { return provider.ReadCodexFile(p) })
}
func verifyCodex(key, source string) {
	launchSignIn("인증 정보로 사용량을 확인하고 있습니다.", source, false, func(context.Context) (string, error) { return key, nil })
}

func launchSignIn(message, source string, local bool, get func(context.Context) (string, error)) {
	if session == nil || loginBusy {
		return
	}
	abortLogin()
	page = signingIn
	loginNote = message
	loginBusy = true
	fields(0)
	ctx, c := context.WithTimeout(context.Background(), loginTimeout)
	loginCancel = c
	out := make(chan signInResult, 1)
	inbox = out
	notify, query := loginNotifier(), fetch[0]
	loginWorkers.Add(1)
	go func() {
		defer loginWorkers.Done()
		defer c()
		r := signInResult{source: source, local: local}
		r.key, r.err = get(ctx)
		var cleanup *login.CleanupError
		if errors.As(r.err, &cleanup) {
			cleanupMu.Lock()
			cleanupWarnings = append(cleanupWarnings, cleanup.Error())
			cleanupMu.Unlock()
			notify()
		}
		if r.err == nil && ctx.Err() == nil {
			r.report, r.err = query(ctx, r.key)
		}
		if errors.Is(ctx.Err(), context.Canceled) {
			return
		}
		if errors.Is(ctx.Err(), context.DeadlineExceeded) {
			r.err = errors.New("로그인 시간이 만료되었습니다. 다시 시도하세요.")
		}
		if r.err != nil {
			r.key = ""
		}
		out <- r
		notify()
	}()
}

func receiveLogin() {
	warnCleanup()
	if page != signingIn || !loginBusy || session == nil {
		return
	}
	var r signInResult
	select {
	case r = <-inbox:
	default:
		return
	}
	abortLogin()
	defer refreshView()
	if r.err != nil {
		loginNote = r.err.Error()
		return
	}
	if !provider.SameCodexLogin(r.key, r.key) {
		r.source = ""
		r.local = false
	}
	if err := session.replaceCodex(r.key, r.local); err != nil {
		loginNote = "인증 정보를 저장할 수 없습니다. 폴더 쓰기 권한을 확인하세요."
		return
	}
	// Supersede any poll for the old account and reuse the verified response.
	if cancel[0] != nil {
		cancel[0]()
		cancel[0] = nil
	}
	ticket++
	active[0] = ticket
	codexSource = r.source
	applyReport(0, r.report)
	back()
}
