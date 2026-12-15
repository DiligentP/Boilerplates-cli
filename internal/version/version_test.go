package version

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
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

func registry(t *testing.T, status int, body string) *httptest.Server {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.EscapedPath() != "/repo/@diligentp%2Fboil" {
			t.Errorf("unexpected path %q", r.URL.EscapedPath())
		}
		w.WriteHeader(status)
		_, _ = w.Write([]byte(body))
	}))
	t.Cleanup(srv.Close)
	return srv
}

func TestLatest(t *testing.T) {
	srv := registry(t, 200, `{"dist-tags":{"latest":"1.4.0"}}`)
	got, err := Latest(srv.URL+"/repo/", "", srv.Client())
	if err != nil || got != "1.4.0" {
		t.Fatalf("got=%q err=%v", got, err)
	}
}

func TestLatestErrors(t *testing.T) {
	for name, tc := range map[string]struct {
		status int
		body   string
	}{
		"unauthorized": {401, ""},
		"bad json":     {200, "nope"},
		"no latest":    {200, `{"dist-tags":{}}`},
	} {
		t.Run(name, func(t *testing.T) {
			srv := registry(t, tc.status, tc.body)
			if _, err := Latest(srv.URL+"/repo/", "", srv.Client()); err == nil {
				t.Fatal("expected error")
			}
		})
	}
}

func TestRunCheckMessages(t *testing.T) {
	srv := registry(t, 200, `{"dist-tags":{"latest":"1.4.0"}}`)
	for current, want := range map[string]string{
		"v1.3.0": "새 버전이 있습니다",
		"v1.4.0": "최신 버전입니다",
		"dev":    "비교하지 않았습니다",
	} {
		var out strings.Builder
		RunCheck(&out, current, srv.URL+"/repo/", "", srv.Client())
		if !strings.Contains(out.String(), want) {
			t.Errorf("current=%s: want %q in:\n%s", current, want, out.String())
		}
	}

	var out strings.Builder
	RunCheck(&out, "v1.0.0", "http://127.0.0.1:1/", "", &http.Client{})
	if !strings.Contains(out.String(), "경고: 최신 버전을 확인하지 못했습니다") {
		t.Errorf("unexpected output:\n%s", out.String())
	}
}

func TestLatestSendsBearerToken(t *testing.T) {
	var got string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		got = r.Header.Get("Authorization")
		_, _ = w.Write([]byte(`{"dist-tags":{"latest":"1.0.0"}}`))
	}))
	t.Cleanup(srv.Close)
	if _, err := Latest(srv.URL, "s3cret", srv.Client()); err != nil || got != "Bearer s3cret" {
		t.Fatalf("auth=%q err=%v", got, err)
	}
}

func TestTokenFor(t *testing.T) {
	t.Setenv(TokenEnv, "")
	t.Setenv("BOIL_TEST_TOKEN", "from-env")
	dir := t.TempDir()
	project := filepath.Join(dir, "project.npmrc")
	home := filepath.Join(dir, "home.npmrc")
	write := func(path, content string) {
		if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	write(project, "@diligentp:registry=https://nexus.example.com/repository/npm-public/\n//other.example.com/:_authToken=nope\n")
	write(home, "//nexus.example.com/repository/npm-hosted/:_authToken=hosted\n//nexus.example.com/repository/npm-public/:_authToken=\"public\"\n")

	reg := "https://nexus.example.com/repository/npm-public/"
	if got := TokenFor(reg, project, home); got != "public" {
		t.Errorf("got %q want public", got)
	}
	write(project, "//nexus.example.com/repository/npm-public/:_authToken=${BOIL_TEST_TOKEN}\n")
	if got := TokenFor(reg, project, home); got != "from-env" {
		t.Errorf("project file should win, got %q", got)
	}
	if got := TokenFor("https://unknown.example.com/", project, home); got != "" {
		t.Errorf("token leaked to another registry: %q", got)
	}
	t.Setenv(TokenEnv, "direct")
	if got := TokenFor(reg, project, home); got != "direct" {
		t.Errorf("env should win, got %q", got)
	}
}
