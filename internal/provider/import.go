package provider

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"errors"
	"io"
	"os"
	"strings"
	"time"
)

// ReadCodexFile reads the selected local profile or a completed isolated login.
// The originating application remains the sole owner of refresh token rotation.
func ReadCodexFile(path string) (string, error) {
	bad := errors.New("Codex의 ChatGPT 로그인 파일을 선택하세요.")
	f, err := os.Open(path)
	if err != nil {
		return "", errors.New("인증 파일을 열 수 없습니다.")
	}
	defer f.Close()
	const limit = 1 << 20
	b, err := io.ReadAll(io.LimitReader(f, limit+1))
	defer clear(b)
	if err != nil || len(b) > limit {
		return "", bad
	}
	var data struct {
		Mode   string `json:"auth_mode"`
		Tokens struct {
			Access string `json:"access_token"`
		} `json:"tokens"`
	}
	if json.Unmarshal(bytes.TrimPrefix(b, []byte{0xef, 0xbb, 0xbf}), &data) != nil {
		return "", bad
	}
	if data.Mode != "" && !strings.EqualFold(data.Mode, "chatgpt") && !strings.EqualFold(data.Mode, "chatgptAuthTokens") {
		return "", bad
	}
	key := data.Tokens.Access
	if key == "" || len(key) > 16384 || strings.ContainsAny(key, " \t\r\n") || strings.HasPrefix(key, "sk-") || strings.HasPrefix(key, "pat:") {
		return "", bad
	}
	if err := CheckCodexToken(key); err != nil {
		return "", err
	}
	return key, nil
}

// Claims are untrusted hints. Only the provider authenticates the credential.
func tokenHints(s string) (sub, scope string, exp int64) {
	parts := strings.SplitN(s, ".", 4)
	if len(parts) != 3 {
		return
	}
	raw, e := base64.RawURLEncoding.DecodeString(parts[1])
	if e != nil {
		return
	}
	var c struct {
		Sub   string
		Scope string
		Exp   int64
		Scp   []string
	}
	if json.Unmarshal(raw, &c) != nil {
		return
	}
	return c.Sub, c.Scope + " " + strings.Join(c.Scp, " "), c.Exp
}

func CheckCodexToken(s string) error {
	_, scope, exp := tokenHints(s)
	for _, v := range strings.Fields(scope) {
		if v == "chatgpt.tokens.use.direct" {
			return errors.New("모델 호출용 토큰은 Codex 잔여량 조회에 사용할 수 없습니다.")
		}
	}
	if exp != 0 && exp <= time.Now().Unix() {
		return errors.New("토큰 만료 · Codex에서 다시 로그인한 뒤 가져오세요.")
	}
	return nil
}

func SameCodexLogin(a, b string) bool {
	sa, _, _ := tokenHints(a)
	sb, _, _ := tokenHints(b)
	acct := codexAccountID(a)
	return sa != "" && sa == sb && acct != "" && acct == codexAccountID(b)
}

func CanUpdateCodex(current, candidate string) bool {
	if current == candidate || !SameCodexLogin(current, candidate) {
		return false
	}
	_, _, oldExpiry := tokenHints(current)
	_, _, newExpiry := tokenHints(candidate)
	return oldExpiry == 0 || newExpiry >= oldExpiry
}
