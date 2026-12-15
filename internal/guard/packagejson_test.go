package guard

import (
	"os"
	"testing"
)

func writePkg(t *testing.T, content string) string {
	t.Helper()
	dir := t.TempDir()
	if err := os.WriteFile(dir+"/"+PackageJSONFile, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
	return dir
}

func TestCheckPackageJSONDetectsExactAndScopedWildcard(t *testing.T) {
	dir := writePkg(t, `{
  "dependencies": {"antd": "5.0.0", "@diligentp/ui": "1.0.0"},
  "devDependencies": {"@mui/material": "6.0.0"}
}`)
	hits, exists, err := CheckPackageJSON(dir, DefaultBlocked)
	if err != nil || !exists {
		t.Fatalf("exists=%v err=%v", exists, err)
	}
	if len(hits) != 2 {
		t.Fatalf("want 2 hits, got %+v", hits)
	}
	names := map[string]bool{hits[0].Name: true, hits[1].Name: true}
	if !names["antd"] || !names["@mui/material"] {
		t.Fatalf("unexpected hits: %+v", hits)
	}
}

func TestCheckPackageJSONNoFile(t *testing.T) {
	hits, exists, err := CheckPackageJSON(t.TempDir(), DefaultBlocked)
	if err != nil || exists || len(hits) != 0 {
		t.Fatalf("hits=%v exists=%v err=%v", hits, exists, err)
	}
}

func TestCheckPackageJSONClean(t *testing.T) {
	dir := writePkg(t, `{"dependencies": {"@diligentp/ui": "1.0.0"}}`)
	hits, _, err := CheckPackageJSON(dir, DefaultBlocked)
	if err != nil || len(hits) != 0 {
		t.Fatalf("hits=%v err=%v", hits, err)
	}
}
