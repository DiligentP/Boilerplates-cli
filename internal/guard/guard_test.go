package guard

import (
	"os"
	"strings"
	"testing"
)

func setup(t *testing.T, content string) string {
	t.Helper()
	dir := t.TempDir()
	if content != "" {
		if err := os.WriteFile(ConfigPath(dir), []byte(content), 0o644); err != nil {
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
	res, err := Merge(dir, DefaultBlocked)
	if err != nil || !res.Created || len(res.Added) != len(DefaultBlocked) {
		t.Fatalf("res=%+v err=%v", res, err)
	}
	check, _ := Check(dir, DefaultBlocked)
	if !check.OK() {
		t.Fatalf("check failed: %+v", check)
	}
}

func TestMergePreservesOtherConfigAndCustomEntries(t *testing.T) {
	dir := setup(t, `{
  // comment
  "plugins": ["react"],
  "rules": {
    "eqeqeq": "error",
    "no-restricted-imports": ["warn", {"patterns": [{"group": ["lodash"], "message": "no"}], "paths": ["moment"]}],
  }
}`)
	res, err := Merge(dir, DefaultBlocked)
	if err != nil || !res.SeverityRaised {
		t.Fatalf("res=%+v err=%v", res, err)
	}
	out := read(t, dir)
	for _, want := range []string{`"plugins"`, `"eqeqeq"`, `"lodash"`, `"moment"`, `"antd"`, `"@mui/*"`} {
		if !strings.Contains(out, want) {
			t.Errorf("missing %s in:\n%s", want, out)
		}
	}
	check, _ := Check(dir, DefaultBlocked)
	if !check.OK() {
		t.Fatalf("check failed: %+v", check)
	}
}

func TestMergeIdempotent(t *testing.T) {
	dir := setup(t, "")
	if _, err := Merge(dir, DefaultBlocked); err != nil {
		t.Fatal(err)
	}
	before := read(t, dir)
	res, err := Merge(dir, DefaultBlocked)
	if err != nil || res.Changed {
		t.Fatalf("res=%+v err=%v", res, err)
	}
	if read(t, dir) != before {
		t.Fatal("file changed on second merge")
	}
}

func TestCheckFailures(t *testing.T) {
	cases := map[string]string{
		"no file":     "",
		"no rule":     `{"rules": {}}`,
		"off":         `{"rules": {"no-restricted-imports": "off"}}`,
		"partial":     `{"rules": {"no-restricted-imports": ["error", {"paths": ["antd"]}]}}`,
		"warn only":   `{"rules": {"no-restricted-imports": ["warn", {"patterns": [{"group": ["antd","@mui/*","@radix-ui/*","styled-components"]}]}]}}`,
		"numeric off": `{"rules": {"no-restricted-imports": [0]}}`,
	}
	for name, content := range cases {
		t.Run(name, func(t *testing.T) {
			res, err := Check(setup(t, content), DefaultBlocked)
			if err != nil || res.OK() {
				t.Fatalf("expected failure, res=%+v err=%v", res, err)
			}
		})
	}
}

func TestCheckNumericErrorSeverity(t *testing.T) {
	dir := setup(t, `{"rules": {"no-restricted-imports": [2, {"paths": ["antd","@mui/*","@radix-ui/*","styled-components"]}]}}`)
	res, err := Check(dir, DefaultBlocked)
	if err != nil || !res.OK() {
		t.Fatalf("res=%+v err=%v", res, err)
	}
}
