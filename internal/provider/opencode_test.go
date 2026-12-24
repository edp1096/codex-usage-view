package provider

import (
	"context"
	"io"
	"net/http"
	"strings"
	"testing"
	"time"
)

type openCodeTransport struct {
	t      *testing.T
	body   string
	status int
}

func (tr *openCodeTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	if req.Method != "GET" || req.URL.String() != "https://opencode.ai/inference/go/v1/usage" ||
		req.Header.Get("Authorization") != "Bearer fake" {
		tr.t.Fatal("unexpected OpenCode request")
	}
	return &http.Response{StatusCode: tr.status, Body: io.NopCloser(strings.NewReader(tr.body))}, nil
}

func TestOpenCodeUsage(t *testing.T) {
	old := client
	t.Cleanup(func() { client = old })
	tr := &openCodeTransport{t: t, status: 200, body: `{"usage":{
		"rolling":{"status":"ok","percent":0,"resetsAt":"2026-12-25T00:00:00.000Z"},
		"weekly":{"status":"rate-limited","percent":100,"resetsAt":"2026-12-28T00:00:00Z"},
		"monthly":{"status":"ok","percent":1,"resetsAt":"2027-01-01T00:00:00Z"}
	}}`}
	client = &http.Client{Transport: tr}
	r, err := OpenCode(t.Context(), " fake ")
	if err != nil || len(r.Windows) != 3 || r.Windows[0].Used != 0 || r.Windows[1].Used != 100 ||
		r.Windows[2].Used != 1 || !r.Windows[0].Reset.Equal(time.Date(2026, 12, 25, 0, 0, 0, 0, time.UTC)) {
		t.Fatalf("unexpected report %+v, %v", r, err)
	}
	tr.body = `{"usage":{"rolling":{"percent":15},"weekly":null,"monthly":null}}`
	r, err = OpenCode(t.Context(), "fake")
	if err != nil || len(r.Windows) != 1 || r.Windows[0].Used != 15 {
		t.Fatalf("null optional windows: %+v, %v", r, err)
	}
	for _, body := range []string{`{}`, `{"usage":{"rolling":null}}`, `{"usage":{"rolling":{}}}`, `{"usage":{"rolling":{"percent":-1}}}`,
		`{"usage":{"rolling":{"percent":101}}}`, `{"usage":{"rolling":{"percent":10,"resetsAt":"oops"}}}`} {
		tr.body = body
		if _, err := OpenCode(context.Background(), "fake"); err == nil {
			t.Errorf("accepted invalid payload %s", body)
		}
	}
	tr.status = 403
	tr.body = `{"error":{"message":"secret"}}`
	if _, err := OpenCode(t.Context(), "fake"); err == nil || strings.Contains(err.Error(), "secret") {
		t.Fatal("expected sanitized error")
	}
}
