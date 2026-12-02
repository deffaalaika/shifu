package cli

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/deffaalaika/shifu/internal/testutil"
)

func TestFlagsRejectStrayArguments(t *testing.T) {
	t.Setenv("SHIFU_HOME", t.TempDir())
	code, _, errOut := run(t, "work", "clone", "--id", "x", "--repo", "app", "--path", "/p", "--base", "main", "--copy", "a", "b")
	if code != 1 || !strings.Contains(errOut, `unexpected argument "b"`) {
		t.Fatalf("exit %d stderr %q", code, errOut)
	}
	code, _, errOut = run(t, "project", "new", "--title", "T", "--repo", "app", "extra")
	if code != 1 || !strings.Contains(errOut, `unexpected argument "extra"`) {
		t.Fatalf("exit %d stderr %q", code, errOut)
	}
}

func TestProjectNewRequiresRepo(t *testing.T) {
	t.Setenv("SHIFU_HOME", t.TempDir())
	code, _, errOut := run(t, "project", "new", "--title", "T")
	if code != 1 || !strings.Contains(errOut, "--repo") {
		t.Fatalf("exit %d stderr %q", code, errOut)
	}
}

func TestAddDirEmptyArgumentDoesNotPanic(t *testing.T) {
	settings := filepath.Join(t.TempDir(), "settings.json")
	code, out, errOut := run(t, "claude-settings", "add-dir", "--settings", settings, "", "/x/.shifu")
	if code != 0 || !strings.Contains(out, `"dir": "/x/.shifu"`) {
		t.Fatalf("exit %d stdout %q stderr %q", code, out, errOut)
	}
}

func TestWorkInfoRemembersClones(t *testing.T) {
	home, _ := filepath.EvalSymlinks(t.TempDir())
	t.Setenv("SHIFU_HOME", home)
	dev := testutil.NewRepo(t)
	dev.Write("a.txt", "a\n")
	sha := dev.Commit("a")
	if code, _, e := run(t, "work", "clone", "--id", "2026-12-02-x", "--repo", "app", "--path", dev.Dir, "--base", "main"); code != 0 {
		t.Fatalf("clone exit %d: %s", code, e)
	}
	code, out, e := run(t, "work", "info", "--id", "2026-12-02-x")
	if code != 0 || !strings.Contains(out, `"app"`) || !strings.Contains(out, sha) || !strings.Contains(out, filepath.Join(home, "work", "2026-12-02-x", "app")) {
		t.Fatalf("work info exit %d: %s %s", code, out, e)
	}
}

const planEditCourse = `---
title: Plan edit
mode: plan
repos:
  - name: app
    base: main
    branch: feat/x
---
# Overview
o
# Setup
s
# Module: One
## Step: Edit
### What
w
@edit Greeting.kt
` + "```kotlin\nval greeting = \"Hi\"\n```\n```kotlin\nval greeting = \"Hello\"\n```\n" + `
### Why
y
## Commit
@message feat: hello
@push now
### Why here
h
`

func TestCompileChecksPlanEditsAgainstTheRepo(t *testing.T) {
	home, _ := filepath.EvalSymlinks(t.TempDir())
	t.Setenv("SHIFU_HOME", home)
	dev := testutil.NewRepo(t)
	dev.Write("Greeting.kt", "package x\n\nval greeting = \"Hi\"\n")
	dev.Commit("base")

	_, out, _ := run(t, "project", "new", "--title", "Plan edit", "--mode", "plan", "--repo", "app")
	var created struct{ ID, Course string }
	decode(t, out, &created)
	os.WriteFile(created.Course, []byte(planEditCourse), 0o600)
	if code, out, _ := run(t, "project", "compile", "--id", created.ID, "--repo-path", "app="+dev.Dir); code != 0 {
		t.Fatalf("valid edit: exit %d %s", code, out)
	}
	os.WriteFile(created.Course, []byte(strings.Replace(planEditCourse, `val greeting = "Hi"`, `val greeting = "Hey"`, 1)), 0o600)
	code, out, _ := run(t, "project", "compile", "--id", created.ID, "--repo-path", "app="+dev.Dir)
	if code != 2 || !strings.Contains(out, "edit-find-missing") {
		t.Fatalf("missing find text: exit %d %s", code, out)
	}
}

func TestProjectNewTakesModeFromProfile(t *testing.T) {
	home, _ := filepath.EvalSymlinks(t.TempDir())
	t.Setenv("SHIFU_HOME", home)
	os.MkdirAll(filepath.Join(home, "profile"), 0o700)
	os.WriteFile(filepath.Join(home, "profile", "answers.json"), []byte(`{"schema":1,"repos":[{"name":"app","path":"/p","mode":"plan"}]}`), 0o600)
	code, out, e := run(t, "project", "new", "--title", "T", "--repo", "app")
	if code != 0 {
		t.Fatalf("exit %d %s", code, e)
	}
	var created struct{ Course string }
	decode(t, out, &created)
	skeleton, _ := os.ReadFile(created.Course)
	if !strings.Contains(string(skeleton), "mode: plan") {
		t.Fatalf("mode not taken from the profile:\n%s", skeleton)
	}
	code, _, e = run(t, "project", "new", "--title", "T2", "--repo", "app", "--mode", "build")
	if code != 1 || !strings.Contains(e, "plan mode") {
		t.Fatalf("mismatching --mode accepted: exit %d %q", code, e)
	}
}
