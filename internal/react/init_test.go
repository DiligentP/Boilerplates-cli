package react

import (
	"os"
	"path/filepath"
	"testing"
)

func TestIsEmptyDirMissing(t *testing.T) {
	empty, err := isEmptyDir(filepath.Join(t.TempDir(), "missing"))
	if err != nil || !empty {
		t.Fatalf("empty=%v err=%v", empty, err)
	}
}

func TestIsEmptyDirEmpty(t *testing.T) {
	empty, err := isEmptyDir(t.TempDir())
	if err != nil || !empty {
		t.Fatalf("empty=%v err=%v", empty, err)
	}
}

func TestIsEmptyDirNonEmpty(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "f"), []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	empty, err := isEmptyDir(dir)
	if err != nil || empty {
		t.Fatalf("empty=%v err=%v", empty, err)
	}
}

func TestScaffoldViteUnsupportedPM(t *testing.T) {
	if err := scaffoldVite("bun", t.TempDir(), os.Stdout); err == nil {
		t.Fatal("expected error for unsupported package manager")
	}
}
