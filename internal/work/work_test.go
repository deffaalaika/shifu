package work

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/deffaalaika/shifu/internal/testutil"
)

func TestCloneUsesUpstreamAndLeavesDevRepoAlone(t *testing.T) {
	home, _ := filepath.EvalSymlinks(t.TempDir())
	t.Setenv("SHIFU_HOME", home)
	dev := testutil.NewRepo(t)
	dev.Write("a.txt", "a\n")
	dev.Write(".gitignore", "local.properties\n")
	a := dev.Commit("a")
	dev.Write("b.txt", "b\n")
	b := dev.Commit("b")
	dev.Git("update-ref", "refs/remotes/origin/main", b) // upstream is ahead of local main
	dev.Git("reset", "-q", "--hard", a)
	dev.Write("local.properties", "sdk.dir=/sdk\n")

	beforeStatus := dev.Git("status", "--porcelain")
	beforeRefs := dev.Git("for-each-ref")

	res, err := Clone("2026-12-02-x", "app", dev.Dir, "main", []string{"local.properties", "missing.properties", "a.txt"})
	if err != nil {
		t.Fatal(err)
	}
	if res.Path != filepath.Join(home, "work", "2026-12-02-x", "app") {
		t.Fatalf("path = %s", res.Path)
	}
	if res.BaseRef != "upstream/main" || res.BaseSHA != b {
		t.Fatalf("base = %s %s, want upstream/main %s", res.BaseRef, res.BaseSHA, b)
	}
	if len(res.Copied) != 1 || res.Copied[0] != "local.properties" {
		t.Fatalf("copied = %v (tracked and missing files must be skipped)", res.Copied)
	}
	if got, _ := os.ReadFile(filepath.Join(res.Path, "local.properties")); string(got) != "sdk.dir=/sdk\n" {
		t.Fatalf("local.properties not copied: %q", got)
	}
	clone := &testutil.Repo{T: t, Dir: res.Path}
	if br := clone.Git("branch", "--show-current"); br != "shifu/2026-12-02-x" {
		t.Fatalf("clone branch = %q", br)
	}
	if after := dev.Git("status", "--porcelain"); after != beforeStatus {
		t.Fatalf("dev status changed:\n%s\n---\n%s", beforeStatus, after)
	}
	if after := dev.Git("for-each-ref"); after != beforeRefs {
		t.Fatalf("dev refs changed:\n%s\n---\n%s", beforeRefs, after)
	}

	if _, err := Clone("2026-12-02-x", "app", dev.Dir, "main", nil); err == nil {
		t.Fatal("second clone into the same place must fail")
	}
	if err := Remove("2026-12-02-x"); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(home, "work", "2026-12-02-x")); !os.IsNotExist(err) {
		t.Fatalf("work dir still there: %v", err)
	}
}

func TestCloneFallsBackToLocalBranch(t *testing.T) {
	home, _ := filepath.EvalSymlinks(t.TempDir())
	t.Setenv("SHIFU_HOME", home)
	dev := testutil.NewRepo(t)
	dev.Write("a.txt", "a\n")
	a := dev.Commit("a")
	res, err := Clone("2026-12-02-y", "app", dev.Dir, "main", nil)
	if err != nil {
		t.Fatal(err)
	}
	if res.BaseRef != "origin/main" || res.BaseSHA != a {
		t.Fatalf("base = %s %s", res.BaseRef, res.BaseSHA)
	}
}

func TestCloneRejectsUnsafeNames(t *testing.T) {
	t.Setenv("SHIFU_HOME", t.TempDir())
	for _, c := range [][2]string{{"../x", "app"}, {"ok", "../app"}, {"ok", "a/b"}} {
		if _, err := Clone(c[0], c[1], t.TempDir(), "main", nil); err == nil {
			t.Errorf("Clone(%q, %q) accepted", c[0], c[1])
		}
	}
}

func TestInfoAfterClone(t *testing.T) {
	home, _ := filepath.EvalSymlinks(t.TempDir())
	t.Setenv("SHIFU_HOME", home)
	dev := testutil.NewRepo(t)
	dev.Write("a.txt", "a\n")
	sha := dev.Commit("a")
	if _, err := Clone("2026-12-02-z", "app", dev.Dir, "main", nil); err != nil {
		t.Fatal(err)
	}
	info, err := Info("2026-12-02-z")
	if err != nil {
		t.Fatal(err)
	}
	if c, ok := info["app"]; !ok || c.BaseSHA != sha || c.Path != filepath.Join(home, "work", "2026-12-02-z", "app") {
		t.Fatalf("info = %+v", info)
	}
}
