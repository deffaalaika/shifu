package course

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/deffaalaika/shifu/internal/gitx"
	"github.com/deffaalaika/shifu/internal/reference"
)

const validBuild = `---
title: Valid course
mode: build
practice: true
repos:
  - name: app
    base: main
    branch: feat/x
---
# Overview
Why we do this.
@screen before.png Before
# Setup
Make a branch.
# Module: First
## Step: Edit the top
### What
Edit A.
@code A.kt#1
### Why
Because.
@concepts x
## Step: The rest
### What
Edit more.
@code A.kt#2
@code B.kt
@generated img.png
@delete old.txt
### Why
Because.
## Commit
@push later
### Why here
Stands alone.
# Module: Second
## Step: C
### What
Edit C.
@code C.kt
### Why
Because.
## Commit
@push now
### Why here
Done.
# Practice
## Quiz: Pick one
- [x] right
- [ ] wrong
### Explain
Because.
## Essay: Explain it
### Key points
- a point
### Model answer
An answer.
# Concepts
## x: Concept X
Text.
`

func hunk(start int) gitx.Hunk {
	return gitx.Hunk{OldStart: start, OldLines: 1, NewStart: start, NewLines: 1,
		Lines: []gitx.Line{{Op: '-', Text: "a"}, {Op: '+', Text: "b"}}}
}

func validRef() *reference.Reference {
	return &reference.Reference{Schema: 1, Repos: map[string]reference.Repo{"app": {Base: "base", Commits: []reference.Commit{
		{SHA: "c1", Subject: "first", Files: []reference.File{
			{Path: "A.kt", Status: "modified", Old: "a\n", New: "b\n", Hunks: []gitx.Hunk{hunk(1), hunk(20)}},
			{Path: "B.kt", Status: "added", New: "class B\n"},
			{Path: "img.png", Status: "added", Binary: true},
			{Path: "old.txt", Status: "deleted", Old: "x\n"},
		}},
		{SHA: "c2", Subject: "second", Files: []reference.File{
			{Path: "C.kt", Status: "modified", Old: "a\n", New: "b\n", Hunks: []gitx.Hunk{hunk(3)}},
		}},
	}}}}
}

func setup(t *testing.T) (*Course, string) {
	t.Helper()
	c, issues := Parse([]byte(validBuild))
	if len(issues) != 0 {
		t.Fatalf("fixture parse issues: %+v", issues)
	}
	assets := t.TempDir()
	if err := os.WriteFile(filepath.Join(assets, "before.png"), []byte("png"), 0o644); err != nil {
		t.Fatal(err)
	}
	return c, assets
}

func TestValidateAcceptsValidCourse(t *testing.T) {
	c, assets := setup(t)
	if issues := Validate(c, validRef(), nil, assets); len(issues) != 0 {
		t.Fatalf("unexpected issues: %+v", issues)
	}
}

func step(c *Course, m, s int) *Step { return &c.Modules[m].Steps[s] }

func TestValidateRules(t *testing.T) {
	cases := []struct {
		code   string
		mutate func(c *Course, ref *reference.Reference)
	}{
		{"front-title", func(c *Course, _ *reference.Reference) { c.Front.Title = "" }},
		{"front-mode", func(c *Course, _ *reference.Reference) { c.Front.Mode = "draft" }},
		{"front-repos", func(c *Course, _ *reference.Reference) { c.Front.Repos[0].Branch = "" }},
		{"unknown-repo", func(c *Course, _ *reference.Reference) { c.Modules[0].Repo = "nope" }},
		{"no-overview", func(c *Course, _ *reference.Reference) { c.Overview = Section{} }},
		{"no-setup", func(c *Course, _ *reference.Reference) { c.Setup = Section{} }},
		{"no-modules", func(c *Course, _ *reference.Reference) { c.Modules = nil }},
		{"step-what", func(c *Course, _ *reference.Reference) { step(c, 0, 0).What = "" }},
		{"step-why", func(c *Course, _ *reference.Reference) { step(c, 0, 0).Why = " " }},
		{"no-commit", func(c *Course, _ *reference.Reference) { c.Modules[0].Commit = nil }},
		{"commit-why", func(c *Course, _ *reference.Reference) { c.Modules[0].Commit.WhyHere = "" }},
		{"commit-push", func(c *Course, _ *reference.Reference) { c.Modules[0].Commit.Push = "" }},
		{"last-push", func(c *Course, _ *reference.Reference) { c.Modules[1].Commit.Push = "later" }},
		{"module-count", func(c *Course, _ *reference.Reference) { c.Modules = c.Modules[:1] }},
		{"uncovered", func(c *Course, _ *reference.Reference) { step(c, 0, 1).Directives = step(c, 0, 1).Directives[1:] }},
		{"duplicate", func(c *Course, _ *reference.Reference) {
			step(c, 0, 1).Directives = append(step(c, 0, 1).Directives, Directive{Kind: "code", Path: "A.kt", Hunk: 1})
		}},
		{"unknown-path", func(c *Course, _ *reference.Reference) {
			step(c, 0, 0).Directives = append(step(c, 0, 0).Directives, Directive{Kind: "code", Path: "Z.kt"})
		}},
		{"hunk-range", func(c *Course, _ *reference.Reference) { step(c, 0, 0).Directives[0].Hunk = 5 }},
		{"binary-needs-generated", func(c *Course, _ *reference.Reference) {
			d := step(c, 0, 1).Directives
			step(c, 0, 1).Directives = append(d[:2:2], d[3])
		}},
		{"delete-needs-directive", func(c *Course, _ *reference.Reference) {
			step(c, 0, 1).Directives = step(c, 0, 1).Directives[:3]
		}},
		{"directive-mode", func(c *Course, _ *reference.Reference) {
			step(c, 1, 0).Directives = append(step(c, 1, 0).Directives, Directive{Kind: "edit", Path: "C.kt"})
		}},
		{"unknown-concept", func(c *Course, _ *reference.Reference) { step(c, 0, 0).Concepts = []string{"y"} }},
		{"bad-concept", func(c *Course, _ *reference.Reference) { c.Concepts[0].ID = "Bad ID" }},
		{"practice-empty", func(c *Course, _ *reference.Reference) { c.Practice = nil }},
		{"quiz-options", func(c *Course, _ *reference.Reference) { c.Practice.Quiz[0].Options = c.Practice.Quiz[0].Options[:1] }},
		{"quiz-correct", func(c *Course, _ *reference.Reference) { c.Practice.Quiz[0].Options[0].Correct = false }},
		{"quiz-explain", func(c *Course, _ *reference.Reference) { c.Practice.Quiz[0].Explain = "" }},
		{"essay-keypoints", func(c *Course, _ *reference.Reference) { c.Practice.Essays[0].KeyPoints = nil }},
		{"essay-model", func(c *Course, _ *reference.Reference) { c.Practice.Essays[0].Model = "" }},
		{"screen-missing", func(c *Course, _ *reference.Reference) { c.Overview.Screens[0].File = "missing.png" }},
		{"screen-missing", func(c *Course, _ *reference.Reference) { c.Overview.Screens[0].File = "../before.png" }},
		{"module-count", func(_ *Course, ref *reference.Reference) { delete(ref.Repos, "app") }},
	}
	for _, tc := range cases {
		t.Run(tc.code, func(t *testing.T) {
			c, assets := setup(t)
			ref := validRef()
			tc.mutate(c, ref)
			issues := Validate(c, ref, nil, assets)
			if !hasCode(issues, tc.code) {
				t.Fatalf("issues %+v lack %q", issues, tc.code)
			}
		})
	}
}

func TestValidateKnownConceptFromRegistry(t *testing.T) {
	c, assets := setup(t)
	step(c, 0, 0).Concepts = []string{"stateflow"}
	if issues := Validate(c, validRef(), map[string]bool{"stateflow": true}, assets); len(issues) != 0 {
		t.Fatalf("issues: %+v", issues)
	}
}

const planCourse = `---
title: Plan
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
Change it.
@edit app/A.kt
` + "```kotlin\nold\n```\n```kotlin\nnew\n```\n" + `
### Why
Because.
## Commit
@message feat: change it
@push now
### Why here
Done.
`

func TestValidatePlanMode(t *testing.T) {
	c, issues := Parse([]byte(planCourse))
	if len(issues) != 0 {
		t.Fatalf("parse issues: %+v", issues)
	}
	if issues := Validate(c, nil, nil, ""); len(issues) != 0 {
		t.Fatalf("valid plan course has issues: %+v", issues)
	}

	c.Modules[0].Commit.Message = ""
	if !hasCode(Validate(c, nil, nil, ""), "commit-message") {
		t.Error("missing @message not reported")
	}

	c, _ = Parse([]byte(planCourse))
	c.Modules[0].Steps[0].Directives = append(c.Modules[0].Steps[0].Directives, Directive{Kind: "code", Path: "A.kt"})
	if !hasCode(Validate(c, nil, nil, ""), "directive-mode") {
		t.Error("@code in plan mode not reported")
	}

	c, _ = Parse([]byte(planCourse))
	c.Modules[0].Steps[0].Directives[0].Blocks = c.Modules[0].Steps[0].Directives[0].Blocks[:1]
	if !hasCode(Validate(c, nil, nil, ""), "directive-blocks") {
		t.Error("@edit with one fence not reported")
	}
}

func TestValidateRejectsMessageInBuildMode(t *testing.T) {
	c, assets := setup(t)
	c.Modules[0].Commit.Message = "feat: something else"
	if !hasCode(Validate(c, validRef(), nil, assets), "commit-message-build") {
		t.Fatal("@message in build mode not reported")
	}
}

func TestCheckEdits(t *testing.T) {
	c, issues := Parse([]byte(planCourse))
	if len(issues) != 0 {
		t.Fatal(issues)
	}
	read := func(content string) func(repo, base, path string) (string, error) {
		return func(repo, base, path string) (string, error) { return content, nil }
	}
	if got := CheckEdits(c, read("x\nold\ny\n")); len(got) != 0 {
		t.Fatalf("unique find text reported: %+v", got)
	}
	if got := CheckEdits(c, read("x\ny\n")); !hasCode(got, "edit-find-missing") {
		t.Fatalf("missing find text not reported: %+v", got)
	}
	if got := CheckEdits(c, read("old\nold\n")); !hasCode(got, "edit-find-ambiguous") {
		t.Fatalf("ambiguous find text not reported: %+v", got)
	}
}

func TestGeneratedCoversAllHunksOfAFile(t *testing.T) {
	c, assets := setup(t)
	ref := validRef()
	// A.kt has two hunks; generated (like a lockfile) instead of shown
	step(c, 0, 0).Directives = nil
	d := step(c, 0, 1).Directives
	step(c, 0, 1).Directives = append([]Directive{{Kind: "generated", Path: "A.kt"}}, d[1:]...)
	for _, i := range Validate(c, ref, nil, assets) {
		if i.Code == "uncovered" || i.Code == "duplicate" {
			t.Fatalf("issue %+v", i)
		}
	}
}
