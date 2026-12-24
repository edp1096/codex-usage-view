package provider

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"time"
)

type Report struct {
	Plan    string
	Windows []Window
	Detail  string
}
type Window struct {
	Label     string
	Used      float64
	Reset     time.Time
	Estimated bool `json:",omitempty"`
}

var client = &http.Client{Timeout: 15 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}

type accessDenied int

func (code accessDenied) Error() string {
	return fmt.Sprintf("접근 거부 (%d) · 인증 정보와 권한 확인", int(code))
}
func IsAccessDenied(err error) bool {
	var denied accessDenied
	return errors.As(err, &denied)
}

func getJSON(ctx context.Context, url, key string, headers map[string]string, dst any) error {
	req, e := http.NewRequestWithContext(ctx, "GET", url, nil)
	if e != nil {
		return errors.New("요청 생성 실패")
	}
	req.Header.Set("Authorization", "Bearer "+key)
	req.Header.Set("Accept", "application/json")
	for k, v := range headers {
		req.Header.Set(k, v)
	}
	r, e := client.Do(req)
	if e != nil {
		return errors.New("연결 실패 · 네트워크 또는 시간 초과")
	}
	defer r.Body.Close()
	switch r.StatusCode {
	case 401, 403:
		return accessDenied(r.StatusCode)
	case 429:
		return errors.New("요청 한도 초과 · 잠시 후 다시 시도")
	}
	if r.StatusCode != 200 {
		return fmt.Errorf("서버 응답 오류 (%d)", r.StatusCode)
	}
	b, e := io.ReadAll(io.LimitReader(r.Body, 2<<20))
	if e != nil || json.Unmarshal(b, dst) != nil {
		return errors.New("응답 형식 오류")
	}
	return nil
}
