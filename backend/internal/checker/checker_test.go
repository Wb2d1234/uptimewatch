package checker

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/Wb2d1234/uptimewatch/backend/internal/domain"
)

func newServer() *httptest.Server {
	mux := http.NewServeMux()
	mux.HandleFunc("/ok", func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(200) })
	mux.HandleFunc("/fail", func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(500) })
	mux.HandleFunc("/slow", func(w http.ResponseWriter, _ *http.Request) {
		time.Sleep(1500 * time.Millisecond)
		w.WriteHeader(200)
	})
	return httptest.NewServer(mux)
}

func plainChecker() *Checker { return &Checker{client: &http.Client{}} }

func TestCheck(t *testing.T) {
	srv := newServer()
	defer srv.Close()
	c := plainChecker()

	cases := []struct {
		name     string
		path     string
		timeout  int
		expected int
		wantUp   bool
		wantErr  string
	}{
		{"expected status", "/ok", 5, 200, true, ""},
		{"unexpected status", "/fail", 5, 200, false, "unexpected status 500"},
		{"custom expected status", "/fail", 5, 500, true, ""},
		{"timeout", "/slow", 1, 200, false, "timeout after 1s"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			res := c.check(context.Background(), domain.DueMonitor{
				ID: 1, URL: srv.URL + tc.path, TimeoutSec: tc.timeout, ExpectedStatus: tc.expected,
			})
			if res.IsUp != tc.wantUp {
				t.Fatalf("IsUp = %v, want %v (err=%v)", res.IsUp, tc.wantUp, res.Error)
			}
			if tc.wantErr != "" && (res.Error == nil || !strings.Contains(*res.Error, tc.wantErr)) {
				t.Fatalf("error = %v, want containing %q", res.Error, tc.wantErr)
			}
		})
	}
}

func TestProductionClientBlocksLoopback(t *testing.T) {
	srv := newServer()
	defer srv.Close()

	c := New(nil, Config{})
	res := c.check(context.Background(), domain.DueMonitor{
		ID: 1, URL: srv.URL + "/ok", TimeoutSec: 5, ExpectedStatus: 200,
	})
	if res.IsUp {
		t.Fatal("loopback must be blocked")
	}
	if res.Error == nil || !strings.Contains(*res.Error, "not allowed") {
		t.Fatalf("error = %v, want 'not allowed'", res.Error)
	}
}
