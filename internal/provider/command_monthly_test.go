package provider

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strings"
	"sync/atomic"
	"testing"
)

func TestCommandMonthlyAllowance(t *testing.T) {
	const summary = `{"totalMonthlyCredits":25,"periodBasis":"billing-period"}`
	for _, tc := range []struct {
		name, extra, top, summary string
		pastDue, direct           bool
		wantUsed                  float64 // Negative means the monthly meter must be absent.
	}{
		{name: "estimated excluding purchased balance", summary: summary, wantUsed: 25},
		{name: "numeric strings", summary: `{"totalMonthlyCredits":" 25.0 ","periodBasis":"billing-period"}`, wantUsed: 25},
		{name: "past due", pastDue: true, summary: summary, wantUsed: -1},
		{name: "summary unavailable", wantUsed: -1},
		{name: "wrong period", summary: `{"totalMonthlyCredits":25,"periodBasis":"calendar-month"}`, wantUsed: -1},
		{name: "invalid amount", summary: `{"totalMonthlyCredits":"NaN","periodBasis":"billing-period"}`, wantUsed: -1},
		{name: "zero spend with balance", summary: `{"totalMonthlyCredits":0,"periodBasis":"billing-period"}`, wantUsed: 0},
		{name: "negative spend", summary: `{"totalMonthlyCredits":-2,"periodBasis":"billing-period"}`, wantUsed: -1},
		{name: "missing period", summary: `{"totalMonthlyCredits":25}`, wantUsed: -1},
		{name: "explicit grant", extra: `,"monthlyCreditsGranted":"150"`, direct: true, wantUsed: 50},
		{name: "explicit monthly meter", extra: `,"windowLimits":{"monthly":{"cap":"200","used":"80"}}`, direct: true, wantUsed: 40},
		{name: "top-level monthly meter", top: `,"monthly":{"cap":100,"used":30}`, direct: true, wantUsed: 30},
	} {
		t.Run(tc.name, func(t *testing.T) {
			status := "active"
			if tc.pastDue {
				status = "past_due"
			}
			var calls atomic.Int32
			r, err := commandUsage(t.Context(), func(_ context.Context, path string, dst any) error {
				var body string
				switch path {
				case "credits":
					body = `{"credits":{"monthlyCredits":"75","purchasedCredits":"40"` + tc.extra + `},
						"windowLimits":{"fiveHour":{"cap":20,"used":10},"weekly":{"cap":50,"used":10}` + tc.top + `}}`
				case "subscriptions":
					body = `{"success":true,"data":{"planId":"individual-goat","status":"` + status + `","currentPeriodEnd":"2099-02-01T00:00:00Z"}}`
				case "usage/summary":
					calls.Add(1)
					if tc.summary == "" {
						return errors.New("summary unavailable")
					}
					body = tc.summary
				default:
					t.Errorf("unexpected billing path %q", path)
					return errors.New("unknown endpoint")
				}
				return json.Unmarshal([]byte(body), dst)
			})
			if err != nil || !strings.Contains(r.Detail, "월 잔액 $75.00") || !strings.Contains(r.Detail, "추가 $40.00") {
				t.Fatalf("balance missing: %+v, %v", r, err)
			}
			if len(r.Windows) < 2 || r.Windows[0].Label != "5시간" || r.Windows[0].Used != 50 ||
				r.Windows[1].Label != "주간" || r.Windows[1].Used != 20 {
				t.Fatalf("lost short windows: %+v", r.Windows)
			}
			if n := calls.Load(); tc.direct && n != 0 || !tc.direct && !tc.pastDue && n != 1 {
				t.Errorf("unexpected summary request count %d", n)
			}
			if tc.wantUsed < 0 {
				if len(r.Windows) != 2 {
					t.Fatalf("unexpected monthly meter: %+v", r.Windows)
				}
				return
			}
			if len(r.Windows) != 3 || r.Windows[2].Label != "월간" || r.Windows[2].Used != tc.wantUsed ||
				r.Windows[2].Estimated != !tc.direct {
				t.Fatalf("monthly meter: %+v, expected used=%v estimated=%v", r.Windows, tc.wantUsed, !tc.direct)
			}
		})
	}
}

type commandMockTransport func(*http.Request) (*http.Response, error)

func (mock commandMockTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	return mock(req)
}

func TestCommandMonthlyRoutes(t *testing.T) {
	old := client
	defer func() { client = old }()
	for _, spent := range []string{"0", "60"} {
		client = &http.Client{Transport: commandMockTransport(func(req *http.Request) (*http.Response, error) {
			if req.Method != "GET" || req.Header.Get("Authorization") != "Bearer fixture" {
				return nil, errors.New("invalid request")
			}
			var body string
			switch req.URL.String() {
			case "https://api.commandcode.ai/alpha/billing/credits":
				body = `{"credits":{"monthlyCredits":0,"purchasedCredits":10}}`
			case "https://api.commandcode.ai/alpha/billing/subscriptions":
				body = `[{"status":"canceled"},{"planId":"individual-goat","status":"active","currentPeriodEnd":1800000000}]`
			case "https://api.commandcode.ai/alpha/usage/summary":
				body = `{"periodBasis":"billing-period","totalMonthlyCredits":` + spent + `}`
			default:
				return nil, errors.New("unexpected path")
			}
			return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(body))}, nil
		})}
		r, err := Command(t.Context(), "fixture")
		if err != nil || r.Plan != "GOAT" {
			t.Fatalf("subscription: %+v %v", r, err)
		}
		if spent == "0" {
			if len(r.Windows) != 0 {
				t.Fatal("zero total must not produce a meter")
			}
		} else if len(r.Windows) != 1 || r.Windows[0].Used != 100 || !r.Windows[0].Estimated || r.Windows[0].Reset.Unix() != 1800000000 {
			t.Fatalf("exhausted monthly: %+v", r)
		}
	}
}
