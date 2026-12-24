package provider

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
)

func TestHTTPPrivacy(t *testing.T) {
	var redirected atomic.Bool
	srv := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/start":
			http.Redirect(w, r, "/target", 302)
		case "/target":
			redirected.Store(true)
		case "/bad":
			http.Error(w, r.Header.Get("Authorization"), 401)
		case "/limit":
			http.Error(w, r.Header.Get("Authorization"), 429)
		case "/invalid":
			fmt.Fprint(w, r.Header.Get("Authorization"))
		}
	}))
	defer srv.Close()
	old := client
	client = srv.Client()
	client.CheckRedirect = old.CheckRedirect
	defer func() { client = old }()
	for _, path := range []string{"/start", "/bad", "/limit", "/invalid"} {
		var dst any
		err := getJSON(t.Context(), srv.URL+path, "private-value", nil, &dst)
		if err == nil || strings.Contains(err.Error(), "private-value") {
			t.Fatalf("unsafe handling of %s", path)
		}
	}
	if redirected.Load() {
		t.Error("followed redirect")
	}
}
