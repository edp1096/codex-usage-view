package provider

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"strconv"
	"strings"
	"time"
)

const commandAPI = "https://api.commandcode.ai/alpha/"

type commandLimit struct {
	Cap, Used, ResetAt json.RawMessage
}

type commandLimits struct {
	FiveHour, Weekly, Monthly commandLimit
}

type commandCredits struct {
	Credits struct {
		MonthlyCredits, MonthlyCreditsGranted, PurchasedCredits json.RawMessage
		WindowLimits                                            commandLimits
	}
	WindowLimits *commandLimits
}

type commandPlan struct {
	PlanID, Status   string
	CurrentPeriodEnd json.RawMessage
}

type commandSubscription struct {
	commandPlan
	Success       *bool
	Data          json.RawMessage
	Subscriptions []commandPlan
	Subscription  *commandPlan
}

// The billing route can return the current subscription or a list of plans.
func (sub *commandSubscription) UnmarshalJSON(raw []byte) error {
	type wire commandSubscription
	if len(raw) > 0 && raw[0] == '[' {
		return json.Unmarshal(raw, &sub.Subscriptions)
	}
	return json.Unmarshal(raw, (*wire)(sub))
}

func (sub commandSubscription) plan() commandPlan {
	if sub.Success != nil && !*sub.Success {
		return commandPlan{}
	}
	if len(sub.Data) > 0 && string(sub.Data) != "null" {
		var data commandSubscription
		if json.Unmarshal(sub.Data, &data) == nil {
			sub = data
		}
	}
	if sub.Subscription != nil {
		return *sub.Subscription
	}
	for _, p := range sub.Subscriptions {
		if p.Status == "active" || p.Status == "trialing" {
			return p
		}
	}
	if len(sub.Subscriptions) > 0 {
		return sub.Subscriptions[0]
	}
	return sub.commandPlan
}

type commandSpend struct {
	PeriodBasis         string
	TotalMonthlyCredits json.RawMessage
}
type commandSummary struct {
	commandSpend
	Success *bool
	Data    *commandSpend
}

// Command uses the API key billing routes. Web sessions use separate endpoints.
func Command(ctx context.Context, key string) (Report, error) {
	return commandUsage(ctx, func(ctx context.Context, path string, dst any) error {
		if path != "usage/summary" {
			path = "billing/" + path
		}
		return getJSON(ctx, commandAPI+path, key, nil, dst)
	})
}

func commandUsage(ctx context.Context, fetch func(context.Context, string, any) error) (Report, error) {
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()

	// The plan name and renewal timestamp are optional. A slow or unavailable
	// subscription lookup must not suppress an otherwise valid credit balance.
	subscriptions := make(chan commandSubscription, 1)
	go func() {
		var sub commandSubscription
		if err := fetch(ctx, "subscriptions", &sub); err != nil {
			sub = commandSubscription{}
		}
		subscriptions <- sub
	}()
	var payload commandCredits
	if err := fetch(ctx, "credits", &payload); err != nil {
		return Report{}, err
	}
	c := payload.Credits
	remaining, ok := commandNumber(c.MonthlyCredits)
	if !ok {
		return Report{}, errors.New("월간 크레딧 응답을 확인할 수 없습니다")
	}
	report := Report{Detail: fmt.Sprintf("월 잔액 $%.2f", remaining)}
	if purchased, ok := commandNumber(c.PurchasedCredits); ok && purchased > 0 {
		report.Detail += fmt.Sprintf(" · 추가 $%.2f", purchased)
	}
	limits := c.WindowLimits
	if payload.WindowLimits != nil {
		limits.FiveHour = mergeLimit(payload.WindowLimits.FiveHour, limits.FiveHour)
		limits.Weekly = mergeLimit(payload.WindowLimits.Weekly, limits.Weekly)
		limits.Monthly = mergeLimit(payload.WindowLimits.Monthly, limits.Monthly)
	}
	for _, entry := range []struct {
		label string
		limit commandLimit
	}{{"5시간", limits.FiveHour}, {"주간", limits.Weekly}} {
		capacity, valid := commandNumber(entry.limit.Cap)
		used, known := commandNumber(entry.limit.Used)
		if valid && capacity > 0 && known {
			report.Windows = append(report.Windows, Window{Label: entry.label, Used: commandPercent(used, capacity), Reset: commandDate(entry.limit.ResetAt)})
		}
	}
	capacity, hasCap := commandNumber(limits.Monthly.Cap)
	grant, hasGrant := commandNumber(c.MonthlyCreditsGranted)
	knownLimit := hasCap && capacity > 0 || hasGrant && grant > 0
	extra, stop := context.WithTimeout(ctx, 3*time.Second)
	defer stop()
	var summary chan commandSummary
	if !knownLimit && remaining >= 0 {
		summary = make(chan commandSummary, 1)
		go func() {
			var data commandSummary
			if fetch(extra, "usage/summary", &data) != nil {
				data = commandSummary{}
			}
			summary <- data
		}()
	}
	var plan commandPlan
	select {
	case sub := <-subscriptions:
		plan = sub.plan()
		report.Plan = strings.ToUpper(strings.TrimPrefix(plan.PlanID, "individual-"))
	case <-time.After(2 * time.Second):
		// Leave time for the independent usage summary if the plan is slow.
	case <-ctx.Done():
		return Report{}, ctx.Err()
	}
	if strings.EqualFold(plan.Status, "past_due") {
		return report, nil
	}
	monthly := Window{Label: "월간", Reset: commandDate(limits.Monthly.ResetAt)}
	if monthly.Reset.IsZero() {
		monthly.Reset = commandDate(plan.CurrentPeriodEnd)
	}
	switch {
	case hasCap && capacity > 0:
		used, ok := commandNumber(limits.Monthly.Used)
		if !ok {
			used = capacity - remaining
		}
		monthly.Used = commandPercent(used, capacity)
	case hasGrant && grant > 0:
		monthly.Used = commandPercent(grant-remaining, grant)
	case summary != nil:
		// Only monthly-plan spend belongs in this estimate. Purchased and
		// free credits have separate balances and no shared reset window.
		var data commandSummary
		select {
		case data = <-summary:
		case <-extra.Done():
			return report, ctx.Err()
		}
		if data.Success != nil && !*data.Success {
			return report, nil
		}
		spend := data.commandSpend
		if data.Data != nil {
			spend = *data.Data
		}
		used, ok := commandNumber(spend.TotalMonthlyCredits)
		total := used + remaining
		if spend.PeriodBasis != "billing-period" || !ok || used < 0 || total <= 0 || math.IsInf(total, 0) {
			return report, nil
		}
		monthly.Used = commandPercent(used, total)
		monthly.Estimated = true
	default:
		return report, nil
	}
	report.Windows = append(report.Windows, monthly)
	return report, nil
}

func mergeLimit(top, nested commandLimit) commandLimit {
	if _, ok := commandNumber(top.Cap); !ok {
		top.Cap = nested.Cap
	}
	if _, ok := commandNumber(top.Used); !ok {
		top.Used = nested.Used
	}
	if commandDate(top.ResetAt).IsZero() {
		top.ResetAt = nested.ResetAt
	}
	return top
}

func commandPercent(used, total float64) float64 {
	return min(100, max(0, used/total*100))
}

func commandNumber(raw json.RawMessage) (float64, bool) {
	n, err := strconv.ParseFloat(strings.TrimSpace(strings.Trim(string(raw), "\"")), 64)
	return n, err == nil && !math.IsNaN(n) && !math.IsInf(n, 0)
}

func commandDate(raw json.RawMessage) time.Time {
	if n, ok := commandNumber(raw); ok && n > 0 && n < 1e14 {
		if n > 1e10 {
			return time.UnixMilli(int64(n))
		}
		return time.UnixMilli(int64(n * 1000))
	}
	var t time.Time
	if json.Unmarshal(raw, &t) != nil {
		return time.Time{}
	}
	return t
}
