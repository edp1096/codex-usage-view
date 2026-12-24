package provider

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"strconv"
	"strings"
	"time"
)

const codexUsageURL = "https://chatgpt.com/backend-api/wham/usage"
const codexIdentityURL = "https://auth.openai.com/api/accounts/v1/user-auth-credential/whoami"

// Codex reads ChatGPT quota with a user-supplied OAuth or Codex access token.
func Codex(ctx context.Context, key string) (Report, error) {
	key = strings.TrimSpace(key)
	key, explicitPAT := strings.CutPrefix(key, "pat:")
	key = strings.TrimSpace(key)
	if key == "" || strings.HasPrefix(key, "sk-") || strings.ContainsAny(key, " \t\r\n") {
		return Report{}, errors.New("ChatGPT OAuth 또는 Codex 액세스 토큰을 입력하세요")
	}
	if err := CheckCodexToken(key); err != nil {
		return Report{}, err
	}
	headers := map[string]string{"OpenAI-Beta": "codex-1"}
	var identity struct {
		AccountID string `json:"chatgpt_account_id"`
		Plan      string `json:"chatgpt_plan_type"`
	}
	if explicitPAT || strings.HasPrefix(key, "at-") {
		if err := getJSON(ctx, codexIdentityURL, key, headers, &identity); err != nil {
			return Report{}, err
		}
		identity.AccountID = strings.TrimSpace(identity.AccountID)
		if identity.AccountID == "" || safeCodexID(identity.AccountID) == "" {
			return Report{}, errors.New("Codex 토큰의 워크스페이스를 확인할 수 없습니다")
		}
	} else {
		identity.AccountID = codexAccountID(key)
	}
	if identity.AccountID != "" {
		headers["ChatGPT-Account-Id"] = identity.AccountID
	}
	var usage codexUsage
	if err := getJSON(ctx, codexUsageURL, key, headers, &usage); err != nil {
		return Report{}, err
	}
	if usage.Plan == "" {
		usage.Plan = identity.Plan
	}
	return usage.report(time.Now())
}

// Unverified JWT claims are only routing hints for the original issuer.
// Opaque access tokens are usable without an account header.
func codexAccountID(token string) string {
	parts := strings.SplitN(token, ".", 4)
	if len(parts) != 3 {
		return ""
	}
	data, err := base64.RawURLEncoding.DecodeString(parts[1])
	if err != nil {
		return ""
	}
	var claims struct {
		AccountID string `json:"chatgpt_account_id"`
		Auth      struct {
			AccountID string `json:"chatgpt_account_id"`
		} `json:"https://api.openai.com/auth"`
	}
	if json.Unmarshal(data, &claims) != nil {
		return ""
	}
	id := claims.AccountID
	if id == "" {
		id = claims.Auth.AccountID
	}
	return safeCodexID(id)
}

func safeCodexID(id string) string {
	if len(id) > 128 {
		return ""
	}
	for _, c := range id {
		if !(c >= 'A' && c <= 'Z' || c >= 'a' && c <= 'z' || c >= '0' && c <= '9' || c == '-' || c == '_') {
			return ""
		}
	}
	return id
}

type codexWindow struct {
	Used    *float64 `json:"used_percent"`
	Seconds int64    `json:"limit_window_seconds"`
	Reset   int64    `json:"reset_at"`
	After   *int64   `json:"reset_after_seconds"`
}

type codexUsage struct {
	Plan  string `json:"plan_type"`
	Limit struct {
		Primary   *codexWindow `json:"primary_window"`
		Secondary *codexWindow `json:"secondary_window"`
	} `json:"rate_limit"`
	Credits struct {
		Unlimited bool            `json:"unlimited"`
		Balance   json.RawMessage `json:"balance"`
	} `json:"credits"`
}

func (u codexUsage) report(now time.Time) (Report, error) {
	r := Report{Plan: u.Plan}
	for i, w := range []*codexWindow{u.Limit.Primary, u.Limit.Secondary} {
		if w == nil || w.Used == nil || *w.Used < 0 || *w.Used > 100 {
			continue
		}
		label := []string{"기본", "추가"}[i]
		switch {
		case w.Seconds == 7*86400:
			label = "주간"
		case w.Seconds > 0 && w.Seconds%3600 == 0:
			label = fmt.Sprintf("%d시간", w.Seconds/3600)
		case w.Seconds > 0 && w.Seconds%60 == 0:
			label = fmt.Sprintf("%d분", w.Seconds/60)
		}
		var reset time.Time
		// Accept seconds and 13-digit milliseconds. Ignore implausible
		// timestamps that could make the report impossible to serialize.
		switch {
		case w.Reset > 0 && w.Reset < 10_000_000_000:
			reset = time.Unix(w.Reset, 0)
		case w.Reset >= 1_000_000_000_000 && w.Reset < 10_000_000_000_000:
			reset = time.UnixMilli(w.Reset)
		case w.After != nil && *w.After >= 0 && *w.After <= 366*86400:
			reset = now.Add(time.Duration(*w.After) * time.Second)
		}
		r.Windows = append(r.Windows, Window{Label: label, Used: *w.Used, Reset: reset})
	}
	if u.Credits.Unlimited {
		r.Detail = "크레딧 무제한"
	} else if balance, err := strconv.ParseFloat(strings.Trim(string(u.Credits.Balance), `"`), 64); err == nil && !math.IsNaN(balance) && !math.IsInf(balance, 0) {
		r.Detail = fmt.Sprintf("잔여 크레딧 %.2f", balance)
	}
	if len(r.Windows) == 0 && r.Detail == "" {
		return Report{}, errors.New("ChatGPT 사용량 정보를 찾을 수 없습니다")
	}
	return r, nil
}
