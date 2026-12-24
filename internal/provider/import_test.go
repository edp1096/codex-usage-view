package provider

import (
	"encoding/base64"
	"os"
	"path/filepath"
	"testing"
)

func TestReadCodexFile(t *testing.T) {
	p := filepath.Join(t.TempDir(), "auth.json")
	for _, tc := range []struct{ body, want string }{
		{`{"auth_mode":"chatgpt","tokens":{"access_token":"fake","refresh_token":"ignored"}}`, "fake"},
		{`{"tokens":{"refresh_token":"ignored"}}`, ""},
		{`{"auth_mode":"apikey","tokens":{"access_token":"other"}}`, ""},
		{`{"tokens":{"access_token":"sk-fake"}}`, ""},
		{`{"tokens":`, ""},
	} {
		if e := os.WriteFile(p, []byte(tc.body), 0600); e != nil {
			t.Fatal(e)
		}
		got, e := ReadCodexFile(p)
		if got != tc.want || (e == nil) != (tc.want != "") {
			t.Error("incorrect import result")
		}
	}
}

func TestCodexTokenPurpose(t *testing.T) {
	for _, claim := range []string{`{"exp":10}`, `{"scope":"openid chatgpt.tokens.use.direct"}`, `{"scp":["chatgpt.tokens.use.direct"]}`} {
		key := "h." + base64.RawURLEncoding.EncodeToString([]byte(claim)) + ".s"
		if CheckCodexToken(key) == nil {
			t.Fatal("accepted expired or inference token")
		}
	}
	if SameCodexLogin("opaque", "opaque") {
		t.Fatal("unknown identity")
	}
}
