package provider

import (
	"context"
	"errors"
	"strings"
	"time"
)

// https://opencode.ai/docs/console/go/#usage
const openCodeUsageURL = "https://opencode.ai/inference/go/v1/usage"

type openCodeMeter struct {
	Percent *float64  `json:"percent"`
	Reset   time.Time `json:"resetsAt"`
}

// OpenCode queries the subscriber's shared Go allowance across all models.
func OpenCode(ctx context.Context, key string) (Report, error) {
	key = strings.TrimSpace(key)
	if key == "" {
		return Report{}, errors.New("OpenCode Go API 키를 입력하세요")
	}
	var data struct {
		Usage map[string]*openCodeMeter `json:"usage"`
	}
	if err := getJSON(ctx, openCodeUsageURL, key, nil, &data); err != nil {
		return Report{}, err
	}
	var report Report
	for _, spec := range []struct{ name, label string }{
		{"rolling", "5시간"}, {"weekly", "주간"}, {"monthly", "월간"},
	} {
		m := data.Usage[spec.name]
		if m == nil && spec.name != "rolling" {
			continue
		}
		// A missing percent must not turn into a full remaining allowance.
		if m == nil || m.Percent == nil || *m.Percent < 0 || *m.Percent > 100 {
			return Report{}, errors.New("OpenCode Go " + spec.label + " 사용률 확인 불가")
		}
		report.Windows = append(report.Windows, Window{
			Label: spec.label, Used: *m.Percent, Reset: m.Reset,
		})
	}
	return report, nil
}
