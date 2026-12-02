package cli

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/deffaalaika/shifu/internal/testutil"
)

func decode(t *testing.T, out string, v any) {
	t.Helper()
	if err := json.Unmarshal([]byte(out), v); err != nil {
		t.Fatalf("stdout is not JSON: %v\n%s", err, out)
	}
}

const flowCourse = `---
title: Flow test
mode: build
repos:
  - name: app
    base: main
    branch: feat/flow
---
# Overview
Add B and change A.
# Setup
` + "```bash\ngit switch -c feat/flow\n```" + `
# Module: Change A
## Step: Edit A
### What
Edit it.
@code A.kt
### Why
Reason.
## Commit
@push now
### Why here
Small and green.
# Module: Add B
## Step: New file
### What
Create B.
@code B.kt
### Why
Reason.
## Commit
@push now
### Why here
Done.
`

func flowRepo(t *testing.T) (*testutil.Repo, string) {
	r := testutil.NewRepo(t)
	r.Write("A.kt", testutil.Lines("a", "b", "c"))
	base := r.Commit("base")
	r.Write("A.kt", testutil.Lines("a", "B", "c"))
	r.Commit("feat: change A")
	r.Write("B.kt", "class B\n")
	r.Commit("feat: add B")
	return r, base
}

func TestProjectFlow(t *testing.T) {
	home, _ := filepath.EvalSymlinks(t.TempDir())
	t.Setenv("SHIFU_HOME", home)
	repo, base := flowRepo(t)

	code, out, errOut := run(t, "project", "new", "--title", "Flow test", "--repo", "app", "--base", "main", "--branch", "feat/flow")
	if code != 0 {
		t.Fatalf("new: exit %d: %s", code, errOut)
	}
	var created struct{ ID, Dir, Course string }
	decode(t, out, &created)
	if !strings.HasSuffix(created.ID, "-flow-test") {
		t.Fatalf("id = %q", created.ID)
	}
	skeleton, _ := os.ReadFile(created.Course)
	if !strings.Contains(string(skeleton), "branch: feat/flow") {
		t.Fatalf("skeleton lacks prefilled repo:\n%s", skeleton)
	}

	code, out, errOut = run(t, "project", "extract", "--id", created.ID, "--repo", "app", "--clone", repo.Dir, "--base", base)
	if code != 0 {
		t.Fatalf("extract: exit %d: %s", code, errOut)
	}
	var ex struct{ Commits, Files int }
	decode(t, out, &ex)
	if ex.Commits != 2 || ex.Files != 2 {
		t.Fatalf("extract = %+v", ex)
	}

	code, out, _ = run(t, "project", "outline", "--id", created.ID)
	if code != 0 || !strings.Contains(out, `"subject": "feat: change A"`) || !strings.Contains(out, `"preview"`) {
		t.Fatalf("outline exit %d:\n%s", code, out)
	}

	if err := os.WriteFile(created.Course, []byte(flowCourse), 0o600); err != nil {
		t.Fatal(err)
	}
	code, out, _ = run(t, "project", "compile", "--id", created.ID)
	if code != 0 || !strings.Contains(out, `"ok": true`) {
		t.Fatalf("compile exit %d:\n%s", code, out)
	}

	code, out, _ = run(t, "project", "publish", "--id", created.ID)
	if code != 0 || !strings.Contains(out, "http://127.0.0.1:4747/#/p/"+created.ID) {
		t.Fatalf("publish exit %d:\n%s", code, out)
	}

	code, out, _ = run(t, "project", "list")
	var list []struct {
		ID, Status string
		Total      int
	}
	decode(t, out, &list)
	if code != 0 || len(list) != 1 || list[0].Total != 2 || list[0].Status != "active" {
		t.Fatalf("list = %+v", list)
	}

	code, out, _ = run(t, "project", "progress", "--id", created.ID)
	if code != 0 || !strings.Contains(out, `"id": "m1s1"`) {
		t.Fatalf("progress exit %d:\n%s", code, out)
	}

	answer := filepath.Join(t.TempDir(), "a.md")
	os.WriteFile(answer, []byte("Because **reasons**."), 0o600)
	if code, _, e := run(t, "project", "qa", "--id", created.ID, "--step", "m1s1", "--question", "why?", "--answer-file", answer); code != 0 {
		t.Fatalf("qa exit %d: %s", code, e)
	}

	if code, _, e := run(t, "project", "done", "--id", created.ID); code != 0 {
		t.Fatalf("done exit %d: %s", code, e)
	}
	_, out, _ = run(t, "project", "list")
	decode(t, out, &list)
	if list[0].Status != "done" {
		t.Fatalf("status after done = %q", list[0].Status)
	}

	code, out, _ = run(t, "concepts", "list")
	if code != 0 || strings.TrimSpace(out) != "[]" {
		t.Fatalf("concepts list exit %d: %s", code, out)
	}
}

func TestCompileReportsIssues(t *testing.T) {
	home, _ := filepath.EvalSymlinks(t.TempDir())
	t.Setenv("SHIFU_HOME", home)
	repo, base := flowRepo(t)
	_, out, _ := run(t, "project", "new", "--title", "Broken", "--repo", "app")
	var created struct{ ID, Course string }
	decode(t, out, &created)
	run(t, "project", "extract", "--id", created.ID, "--repo", "app", "--clone", repo.Dir, "--base", base)
	broken := strings.Replace(flowCourse, "### Why\nReason.\n## Commit\n@push now\n### Why here\nSmall", "## Commit\n@push now\n### Why here\nSmall", 1)
	os.WriteFile(created.Course, []byte(broken), 0o600)

	code, out, _ := run(t, "project", "compile", "--id", created.ID)
	if code != 2 {
		t.Fatalf("exit %d, want 2:\n%s", code, out)
	}
	if !strings.Contains(out, `"code": "step-why"`) {
		t.Fatalf("issues lack step-why:\n%s", out)
	}
}

func TestProjectRequiresID(t *testing.T) {
	code, _, errOut := run(t, "project", "compile")
	if code != 1 || !strings.Contains(errOut, "--id") {
		t.Fatalf("exit %d stderr %q", code, errOut)
	}
}
