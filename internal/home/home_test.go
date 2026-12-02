package home

import (
	"os"
	"path/filepath"
	"testing"
)

func TestDirUsesEnv(t *testing.T) {
	base, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	want := filepath.Join(base, "data")
	t.Setenv("SHIFU_HOME", want)

	got, err := Dir()
	if err != nil {
		t.Fatal(err)
	}
	if got != want {
		t.Fatalf("Dir() = %q, want %q", got, want)
	}
	info, err := os.Stat(got)
	if err != nil {
		t.Fatal(err)
	}
	if perm := info.Mode().Perm(); perm != 0o700 {
		t.Fatalf("mode = %o, want 700", perm)
	}
}

func TestPathJoinsUnderDir(t *testing.T) {
	base, _ := filepath.EvalSymlinks(t.TempDir())
	t.Setenv("SHIFU_HOME", base)
	got, err := Path("projects", "x")
	if err != nil {
		t.Fatal(err)
	}
	if want := filepath.Join(base, "projects", "x"); got != want {
		t.Fatalf("Path = %q, want %q", got, want)
	}
}
