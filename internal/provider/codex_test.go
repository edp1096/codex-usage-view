package provider

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"testing"
	"time"
)

type codexTransport func(*http.Request) (*http.Response, error)

func (fn codexTransport) RoundTrip(req *http.Request) (*http.Response, error) { return fn(req) }

func TestCodex(t *testing.T) {
	original := client
	t.Cleanup(func() { client = original })
	token := "h." + base64.RawURLEncoding.EncodeToString([]byte(`{"https://api.openai.com/auth":{"chatgpt_account_id":"acct-1"}}`)) + ".s"
	client = &http.Client{Transport: codexTransport(func(req *http.Request) (*http.Response, error) {
		if req.Method != "GET" || req.URL.String() != codexUsageURL || req.Header.Get("Authorization") != "Bearer "+token || req.Header.Get("ChatGPT-Account-Id") != "acct-1" {
			t.Fatal("incorrect request")
		}
		return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(`{
			"plan_type":"plus","credits":{"balance":"1.35"},
			"rate_limit":{
				"primary_window":{"used_percent":0,"limit_window_seconds":18000,"reset_at":1800000000},
				"secondary_window":{"used_percent":92,"limit_window_seconds":604800}
			}}`))}, nil
	})}
	if _, err := Codex(context.Background(), "sk-example"); err == nil {
		t.Fatal("unexpected API key acceptance")
	}
	r, err := Codex(context.Background(), token)
	if err != nil || r.Plan != "plus" || r.Detail != "잔여 크레딧 1.35" || len(r.Windows) != 2 || r.Windows[0].Label != "5시간" || r.Windows[0].Used != 0 || r.Windows[0].Reset.Unix() != 1800000000 || r.Windows[1].Label != "주간" || r.Windows[1].Used != 92 || !r.Windows[1].Reset.IsZero() {
		t.Fatalf("unexpected response %+v %v", r, err)
	}
}

func TestCodexVariations(t *testing.T) {
	now := time.Unix(1700000000, 0)
	for _, tt := range []struct {
		raw    string
		valid  bool
		detail string
	}{
		{`{}`, false, ""},
		{`{"rate_limit":{"primary_window":{"reset_at":1}}}`, false, ""},
		{`{"rate_limit":{"primary_window":{"used_percent":-1}}}`, false, ""},
		{`{"credits":{"balance":0}}`, true, "잔여 크레딧 0.00"},
		{`{"credits":{"unlimited":true}}`, true, "크레딧 무제한"},
		{`{"rate_limit":{"primary_window":{"limit_window_seconds":604800,"used_percent":100,"reset_after_seconds":17}}}`, true, ""},
	} {
		var u codexUsage
		if err := json.Unmarshal([]byte(tt.raw), &u); err != nil {
			t.Fatal(err)
		}
		r, err := u.report(now)
		if (err == nil) != tt.valid || r.Detail != tt.detail {
			t.Errorf("%s: %+v %v", tt.raw, r, err)
		}
		if tt.valid && tt.detail == "" && (len(r.Windows) != 1 || r.Windows[0].Label != "주간" || !r.Windows[0].Reset.Equal(now.Add(17*time.Second))) {
			t.Errorf("incorrect weekly window %+v", r)
		}
	}
}

func TestCodexResetUnitsAndBounds(t *testing.T) {
	now := time.Unix(1700000000, 0)
	used := 10.0
	after := int64(45)
	for _, tt := range []struct {
		raw      int64
		fallback *int64
		want     time.Time
	}{
		{1800000000, nil, time.Unix(1800000000, 0)},
		{1800000000123, &after, time.UnixMilli(1800000000123)},
		{1800000000123000, nil, time.Time{}},
		{9223372036854775807, &after, now.Add(45 * time.Second)},
	} {
		var u codexUsage
		u.Limit.Primary = &codexWindow{Used: &used, Reset: tt.raw, After: tt.fallback}
		r, err := u.report(now)
		if err != nil || len(r.Windows) != 1 || !r.Windows[0].Reset.Equal(tt.want) {
			t.Fatalf("reset %d: %+v, %v", tt.raw, r, err)
		}
		if _, err := json.Marshal(r); err != nil {
			t.Fatalf("reset %d: %v", tt.raw, err)
		}
	}
}

func TestCodexAccountID(t *testing.T) {
	for _, token := range []string{"opaque", "a.%.b", "a." + base64.RawURLEncoding.EncodeToString([]byte(`{"chatgpt_account_id":"id\r\nvalue"}`)) + ".b"} {
		if codexAccountID(token) != "" {
			t.Fatal("invalid account ID accepted")
		}
	}
}

func TestCodexPAT(t *testing.T) {
	original := client
	t.Cleanup(func() { client = original })
	for _, tt := range []struct {
		input, key, whoami string
		ok                 bool
	}{
		{"at-example", "at-example", `{"chatgpt_plan_type":"enterprise","chatgpt_account_id":"workspace"}`, true},
		{"pat:opaque", "opaque", `{"chatgpt_plan_type":"enterprise","chatgpt_account_id":"workspace"}`, true},
		{"at-example", "at-example", `{}`, false},
	} {
		calls := 0
		client = &http.Client{Transport: codexTransport(func(req *http.Request) (*http.Response, error) {
			calls++
			if req.Header.Get("Authorization") != "Bearer "+tt.key {
				t.Fatal("invalid PAT header")
			}
			body := tt.whoami
			if calls == 1 {
				if req.URL.String() != codexIdentityURL || req.Header.Get("ChatGPT-Account-Id") != "" {
					t.Fatal("incorrect identity request")
				}
			} else {
				if !tt.ok || req.URL.String() != codexUsageURL || req.Header.Get("ChatGPT-Account-Id") != "workspace" {
					t.Fatal("incorrect usage request")
				}
				body = `{"rate_limit":{"primary_window":{"used_percent":50}}}`
			}
			return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(body))}, nil
		})}
		r, err := Codex(context.Background(), tt.input)
		if (err == nil) != tt.ok || (tt.ok && (r.Plan != "enterprise" || calls != 2)) || (!tt.ok && calls != 1) {
			t.Fatalf("unexpected PAT result %+v %v", r, err)
		}
	}
}
