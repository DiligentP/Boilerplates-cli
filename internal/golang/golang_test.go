package golang

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func setup(t *testing.T, config string) string {
	t.Helper()
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, GoModFile), []byte("module x\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if config != "" {
		if err := os.WriteFile(ConfigPath(dir), []byte(config), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return dir
}

func read(t *testing.T, dir string) string {
	t.Helper()
	b, err := os.ReadFile(ConfigPath(dir))
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

func TestMergeCreatesFile(t *testing.T) {
	dir := setup(t, "")
	res, err := Merge(dir, DefaultLinters)
	if err != nil || !res.Created || len(res.Added) != len(DefaultLinters) {
		t.Fatalf("res=%+v err=%v", res, err)
	}
	out := read(t, dir)
	if !strings.Contains(out, `version: "2"`) {
		t.Errorf("missing version in:\n%s", out)
	}
	for _, l := range DefaultLinters {
		if !strings.Contains(out, "- "+l) {
			t.Errorf("missing %s in:\n%s", l, out)
		}
	}
}

func TestMergePreservesAndAdds(t *testing.T) {
	dir := setup(t, `version: "2"

# my comment
linters:
  default: none
  enable:
    - govet
    - errcheck # keep
  settings:
    revive:
      rules: []
formatters:
  enable:
    - gofmt
`)
	res, err := Merge(dir, DefaultLinters)
	if err != nil || !res.Changed || len(res.Added) != 2 {
		t.Fatalf("res=%+v err=%v", res, err)
	}
	out := read(t, dir)
	for _, want := range []string{"# my comment", "- govet", "- errcheck # keep", "- staticcheck", "- revive", "formatters:\n  enable:\n    - gofmt"} {
		if !strings.Contains(out, want) {
			t.Errorf("missing %q in:\n%s", want, out)
		}
	}
	if strings.Count(out, "errcheck") != 1 {
		t.Errorf("errcheck duplicated in:\n%s", out)
	}
	if strings.Index(out, "- staticcheck") > strings.Index(out, "settings:") {
		t.Errorf("new linters landed outside linters.enable:\n%s", out)
	}
}

func TestMergeAddsEnableUnderExistingLinters(t *testing.T) {
	dir := setup(t, "version: \"2\"\nlinters:\n  default: none\n")
	if _, err := Merge(dir, DefaultLinters); err != nil {
		t.Fatal(err)
	}
	out := read(t, dir)
	if !strings.Contains(out, "  default: none") || !strings.Contains(out, "  enable:\n    - errcheck") {
		t.Errorf("unexpected result:\n%s", out)
	}
}

func TestMergeAddsLintersBlock(t *testing.T) {
	dir := setup(t, "version: \"2\"\nrun:\n  timeout: 5m\n")
	if _, err := Merge(dir, DefaultLinters); err != nil {
		t.Fatal(err)
	}
	out := read(t, dir)
	if !strings.Contains(out, "timeout: 5m") || !strings.Contains(out, "linters:\n  enable:\n    - errcheck") {
		t.Errorf("unexpected result:\n%s", out)
	}
}

func TestMergeIdempotent(t *testing.T) {
	dir := setup(t, "")
	if _, err := Merge(dir, DefaultLinters); err != nil {
		t.Fatal(err)
	}
	before := read(t, dir)
	res, err := Merge(dir, DefaultLinters)
	if err != nil || res.Changed {
		t.Fatalf("res=%+v err=%v", res, err)
	}
	if read(t, dir) != before {
		t.Fatal("file changed on second merge")
	}
}

func TestMergeRejectsUnsupportedFormats(t *testing.T) {
	cases := map[string]string{
		"v1 no version": "linters:\n  enable:\n    - govet\n",
		"version 1":     "version: \"1\"\n",
		"flow linters":  "version: \"2\"\nlinters: {enable: [govet]}\n",
		"flow enable":   "version: \"2\"\nlinters:\n  enable: [govet]\n",
	}
	for name, content := range cases {
		t.Run(name, func(t *testing.T) {
			dir := setup(t, content)
			if _, err := Merge(dir, DefaultLinters); err == nil {
				t.Fatal("expected error")
			}
			if read(t, dir) != content {
				t.Fatal("file was modified despite error")
			}
		})
	}
}

func TestRequireGoMod(t *testing.T) {
	dir := t.TempDir()
	if err := Init(InitOptions{Dir: dir, Out: &strings.Builder{}}); err == nil {
		t.Fatal("init: expected error without go.mod")
	}
	if _, err := RunCheck(dir, &strings.Builder{}); err == nil {
		t.Fatal("check: expected error without go.mod")
	}
	if err := RunDoctor(dir, &strings.Builder{}); err == nil {
		t.Fatal("doctor: expected error without go.mod")
	}
}

type fakeTools struct {
	missing map[string]bool
	results map[string]error
	stdout  map[string]string
	calls   []string
}

func (f *fakeTools) install(t *testing.T) {
	t.Helper()
	oldLook, oldRun := lookPath, run
	t.Cleanup(func() { lookPath, run = oldLook, oldRun })
	lookPath = func(name string) (string, error) {
		if f.missing[name] {
			return "", errors.New("not found")
		}
		return name, nil
	}
	run = func(_, name string, _ ...string) (string, string, error) {
		f.calls = append(f.calls, name)
		return f.stdout[name], "", f.results[name]
	}
}

func TestCheckPasses(t *testing.T) {
	(&fakeTools{}).install(t)
	var out strings.Builder
	ok, err := RunCheck(setup(t, `version: "2"`+"\n"), &out)
	if err != nil || !ok || !strings.HasPrefix(out.String(), "OK") {
		t.Fatalf("ok=%v err=%v out=%q", ok, err, out.String())
	}
}

func TestCheckMissingConfigSkipsTools(t *testing.T) {
	f := &fakeTools{}
	f.install(t)
	var out strings.Builder
	ok, err := RunCheck(setup(t, ""), &out)
	if err != nil || ok || !strings.Contains(out.String(), "boil go init") {
		t.Fatalf("ok=%v err=%v out=%q", ok, err, out.String())
	}
	if len(f.calls) != 0 {
		t.Fatalf("tools ran despite missing config: %v", f.calls)
	}
}

func TestCheckMissingGolangciLintFails(t *testing.T) {
	f := &fakeTools{missing: map[string]bool{"golangci-lint": true}}
	f.install(t)
	var out strings.Builder
	ok, err := RunCheck(setup(t, `version: "2"`+"\n"), &out)
	if err != nil || ok || !strings.Contains(out.String(), "golangci-lint를 PATH에서 찾을 수 없습니다") {
		t.Fatalf("ok=%v err=%v out=%q", ok, err, out.String())
	}
	if len(f.calls) != 0 {
		t.Fatalf("tools ran despite missing golangci-lint: %v", f.calls)
	}
}

func TestCheckReportsEachFailureKind(t *testing.T) {
	f := &fakeTools{
		stdout:  map[string]string{"gofmt": "a.go\nvendor/b.go\n"},
		results: map[string]error{"go": errors.New("exit status 1"), "golangci-lint": errors.New("exit status 1")},
	}
	f.install(t)
	var out strings.Builder
	ok, err := RunCheck(setup(t, `version: "2"`+"\n"), &out)
	if err != nil || ok {
		t.Fatalf("ok=%v err=%v", ok, err)
	}
	s := out.String()
	for _, want := range []string{"FAIL", "포맷 깨짐: a.go", "gofmt -w a.go", "go vet:", "golangci-lint:"} {
		if !strings.Contains(s, want) {
			t.Errorf("missing %q in:\n%s", want, s)
		}
	}
	if strings.Contains(s, "vendor/b.go") {
		t.Errorf("vendor file should be ignored:\n%s", s)
	}
}

func TestDoctorNeverFails(t *testing.T) {
	(&fakeTools{
		missing: map[string]bool{"golangci-lint": true},
	}).install(t)
	var out strings.Builder
	if err := RunDoctor(setup(t, ""), &out); err != nil {
		t.Fatal(err)
	}
	s := out.String()
	if !strings.Contains(s, "golangci-lint를 PATH에서 찾을 수 없습니다") || !strings.Contains(s, "boil go init") {
		t.Errorf("unexpected output:\n%s", s)
	}
}

func TestDoctorWarnsOnGolangciLintV1(t *testing.T) {
	(&fakeTools{
		stdout: map[string]string{"golangci-lint": "golangci-lint has version 1.64.8 built with go1.24"},
	}).install(t)
	var out strings.Builder
	if err := RunDoctor(setup(t, `version: "2"`+"\n"), &out); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out.String(), "golangci-lint v1.64.8 감지") {
		t.Errorf("unexpected output:\n%s", out.String())
	}
}
