package version

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestCompare(t *testing.T) {
	cases := []struct {
		a, b string
		want int
		ok   bool
	}{
		{"v1.2.3", "v1.2.3", 0, true},
		{"v1.2.3", "1.2.4", -1, true},
		{"v1.10.0", "v1.9.9", 1, true},
		{"v2.0.0-rc1", "v2.0.0", 0, true},
		{"dev", "v1.0.0", 0, false},
		{"v1.0", "v1.0.0", 0, false},
	}
	for _, c := range cases {
		got, ok := Compare(c.a, c.b)
		if got != c.want || ok != c.ok {
			t.Errorf("Compare(%q, %q) = %d,%v want %d,%v", c.a, c.b, got, ok, c.want, c.ok)
		}
	}
}

func release(t *testing.T, status int, body string) *httptest.Server {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if got := r.Header.Get("Accept"); got != "application/vnd.github+json" {
			t.Errorf("unexpected Accept %q", got)
		}
		w.WriteHeader(status)
		_, _ = w.Write([]byte(body))
	}))
	t.Cleanup(srv.Close)
	return srv
}

func TestLatest(t *testing.T) {
	srv := release(t, 200, `{"tag_name":"v1.4.0"}`)
	got, err := Latest(srv.URL, srv.Client())
	if err != nil || got != "v1.4.0" {
		t.Fatalf("got=%q err=%v", got, err)
	}
}

func TestLatestErrors(t *testing.T) {
	for name, tc := range map[string]struct {
		status int
		body   string
	}{
		"not found":    {404, ""},
		"rate limited": {403, ""},
		"bad json":     {200, "nope"},
		"no tag":       {200, `{}`},
	} {
		t.Run(name, func(t *testing.T) {
			srv := release(t, tc.status, tc.body)
			if _, err := Latest(srv.URL, srv.Client()); err == nil {
				t.Fatal("expected error")
			}
		})
	}
}

func TestRunCheckMessages(t *testing.T) {
	srv := release(t, 200, `{"tag_name":"v1.4.0"}`)
	for current, want := range map[string]string{
		"v1.3.0": "새 버전이 있습니다",
		"v1.4.0": "최신 버전입니다",
		"dev":    "비교하지 않았습니다",
	} {
		var out strings.Builder
		RunCheck(&out, current, srv.URL, srv.Client())
		if !strings.Contains(out.String(), want) {
			t.Errorf("current=%s: want %q in:\n%s", current, want, out.String())
		}
	}

	var out strings.Builder
	RunCheck(&out, "v1.0.0", "http://127.0.0.1:1/", &http.Client{})
	if !strings.Contains(out.String(), "경고: 최신 버전을 확인하지 못했습니다") {
		t.Errorf("unexpected output:\n%s", out.String())
	}
}
