package cli

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/deffaalaika/shifu/internal/store"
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

func TestNoLoginItem(t *testing.T) {
	t.Setenv("SHIFU_HOME", t.TempDir())
	if code, _, _ := run(t, "autostart", "status"); code == 0 {
		t.Fatal("the website must not start at login: no autostart command")
	}
	_, out, _ := run(t, "help")
	if strings.Contains(strings.ToLower(out), "login") {
		t.Fatalf("help still mentions login:\n%s", out)
	}
}

func TestRecompileKeepsProgressOnItsStep(t *testing.T) {
	home, _ := filepath.EvalSymlinks(t.TempDir())
	t.Setenv("SHIFU_HOME", home)
	dev := testutil.NewRepo(t)
	dev.Write("Greeting.kt", "package x\n\nval greeting = \"Hi\"\n")
	dev.Commit("base")
	_, out, _ := run(t, "project", "new", "--title", "Plan edit", "--mode", "plan", "--repo", "app")
	var created struct{ ID, Course string }
	decode(t, out, &created)
	os.WriteFile(created.Course, []byte(planEditCourse), 0o600)
	if code, out, _ := run(t, "project", "compile", "--id", created.ID); code != 0 {
		t.Fatalf("compile: exit %d %s", code, out)
	}
	p := store.Progress{Steps: map[string]store.StepState{"m1s1": {Done: true}}, Notes: map[string]string{"m1s1": "my words"}, LastStep: "m1s1"}
	if err := store.SaveProgress(created.ID, p); err != nil {
		t.Fatal(err)
	}
	store.AppendQA(created.ID, store.QA{Step: "m1s1", Q: "why?", AHTML: "<p>because</p>"})

	// Republish with a clarifying step inserted before the one they finished.
	inserted := strings.Replace(planEditCourse, "## Step: Edit", "## Step: Read the file first\n### What\nr\n### Why\nr\n\n## Step: Edit", 1)
	os.WriteFile(created.Course, []byte(inserted), 0o600)
	if code, out, _ := run(t, "project", "compile", "--id", created.ID); code != 0 {
		t.Fatalf("recompile: exit %d %s", code, out)
	}
	got, _ := store.LoadProgress(created.ID)
	if got.Steps["m1s1"].Done || !got.Steps["m1s2"].Done || got.Notes["m1s2"] != "my words" || got.LastStep != "m1s2" {
		t.Fatalf("progress did not follow its step: %+v", got)
	}
	if pj, _ := store.LoadProject(created.ID); pj == nil || pj.Built == "" {
		t.Fatal("project.json has no build stamp for pages to send back")
	}
	qa, _ := store.LoadQA(created.ID)
	if len(qa) != 1 || qa[0].Step != "m1s2" {
		t.Fatalf("answer did not follow its step: %+v", qa)
	}
}
