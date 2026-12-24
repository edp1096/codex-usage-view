package provider

import (
	"context"
	"encoding/json"
	"errors"
	"testing"
	"time"
)

func commandFixture(credits, subscriptions string) (Report, error) {
	return commandUsage(context.Background(), func(_ context.Context, path string, dst any) error {
		switch path {
		case "credits":
			return json.Unmarshal([]byte(credits), dst)
		case "subscriptions":
			return json.Unmarshal([]byte(subscriptions), dst)
		}
		return errors.New("invalid billing path")
	})
}

func TestCommandGOAT(t *testing.T) {
	r, err := commandFixture(`{
		"credits":{"monthlyCredits":"75","monthlyCreditsGranted":100,"purchasedCredits":" 4.5 "},
		"windowLimits":{"fiveHour":{"cap":20,"used":"10","resetAt":1800000000},
		"weekly":{"cap":"50","used":65,"resetAt":"1800000000123"}}
	}`, `{"success":true,"data":{"planId":"individual-goat","currentPeriodEnd":"2027-02-01T00:00:00Z"}}`)
	if err != nil || r.Plan != "GOAT" || r.Detail != "월 잔액 $75.00 · 추가 $4.50" || len(r.Windows) != 3 {
		t.Fatalf("got %+v, %v", r, err)
	}
	for i, w := range []Window{
		{Label: "5시간", Used: 50, Reset: time.Unix(1800000000, 0)},
		{Label: "주간", Used: 100, Reset: time.UnixMilli(1800000000123)},
		{Label: "월간", Used: 25, Reset: time.Date(2027, 2, 1, 0, 0, 0, 0, time.UTC)},
	} {
		if got := r.Windows[i]; got.Label != w.Label || got.Used != w.Used || !got.Reset.Equal(w.Reset) {
			t.Errorf("window %d: got %+v, want %+v", i, got, w)
		}
	}
}

func TestCommandMissingSubscriptionAndGrant(t *testing.T) {
	r, err := commandFixture(`{"credits":{"monthlyCredits":0,"windowLimits":{
		"fiveHour":{"cap":0,"used":10},"weekly":{"cap":50,"used":0}}}}`, "")
	if err != nil || r.Plan != "" || r.Detail != "월 잔액 $0.00" || len(r.Windows) != 1 || r.Windows[0].Label != "주간" || r.Windows[0].Used != 0 {
		t.Fatalf("got %+v, %v", r, err)
	}
}

func TestCommandInvalidCredits(t *testing.T) {
	for _, body := range []string{`{}`, `{"credits":{"monthlyCredits":"NaN"}}`, `{"credits":{"monthlyCredits":null}}`} {
		if _, err := commandFixture(body, `{"success":true,"data":null}`); err == nil {
			t.Errorf("accepted %s", body)
		}
	}
}

func TestCommandPartialLimits(t *testing.T) {
	r, e := commandFixture(`{"credits":{"monthlyCredits":2,"windowLimits":{"fiveHour":{"cap":20,"used":6},"weekly":{"cap":50,"used":10}}},"windowLimits":{"fiveHour":{"used":10}}}`, "")
	if e != nil || len(r.Windows) != 2 || r.Windows[0].Used != 50 || r.Windows[1].Used != 20 {
		t.Fatalf("partial limits %+v, %v", r, e)
	}
}
