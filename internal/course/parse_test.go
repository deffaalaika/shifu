package course

import (
	"os"
	"strings"
	"testing"
)

func mustRead(t *testing.T, path string) []byte {
	t.Helper()
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return b
}

func hasCode(issues []Issue, code string) bool {
	for _, i := range issues {
		if i.Code == code {
			return true
		}
	}
	return false
}

func TestParseFull(t *testing.T) {
	c, issues := Parse(mustRead(t, "testdata/full.md"))
	if len(issues) != 0 {
		t.Fatalf("issues: %+v", issues)
	}
	if c.Front.Title != "Show an inline error on the login screen" || c.Front.Mode != "build" || !c.Front.Practice {
		t.Errorf("front = %+v", c.Front)
	}
	if len(c.Front.Repos) != 1 || c.Front.Repos[0].Branch != "feat/login-inline-error" {
		t.Errorf("repos = %+v", c.Front.Repos)
	}
	if len(c.Overview.Screens) != 2 || c.Overview.Screens[0].File != "before.png" ||
		c.Overview.Screens[0].Caption != "Before: the toast disappears after two seconds" {
		t.Errorf("screens = %+v", c.Overview.Screens)
	}
	if strings.Contains(c.Overview.Markdown, "@screen") {
		t.Error("directive leaked into overview markdown")
	}
	if !strings.Contains(c.Setup.Markdown, "git switch -c feat/login-inline-error") {
		t.Error("setup lost its code block")
	}
	if len(c.Modules) != 2 {
		t.Fatalf("modules = %d, want 2", len(c.Modules))
	}
	m1 := c.Modules[0]
	if m1.Repo != "app" || len(m1.Steps) != 2 || m1.Commit == nil || len(m1.Reviewer) != 1 {
		t.Fatalf("module 1 = repo %q steps %d commit %v reviewer %d", m1.Repo, len(m1.Steps), m1.Commit, len(m1.Reviewer))
	}
	if !strings.HasPrefix(m1.Goal, "The ViewModel owns") {
		t.Errorf("goal = %q", m1.Goal)
	}
	if m1.Commit.Push != "now" || !strings.HasPrefix(m1.Commit.WhyHere, "State and logic") || !strings.HasPrefix(m1.Commit.PushWhy, "Pushing now") {
		t.Errorf("commit = %+v", m1.Commit)
	}
	if m1.Reviewer[0].Q != "Why not a one-shot event for the error?" || !strings.HasPrefix(m1.Reviewer[0].A, "Because") {
		t.Errorf("reviewer = %+v", m1.Reviewer)
	}
	s1 := m1.Steps[0]
	if s1.Title != "Add the error to the UI state" || s1.What == "" || s1.Why == "" || s1.Watch == "" {
		t.Errorf("step 1 = %+v", s1)
	}
	if c.PR == nil || c.PR.Title != "Show login errors inline" {
		t.Errorf("pr = %+v", c.PR)
	}
	if c.Practice == nil || len(c.Practice.Quiz) != 1 || len(c.Practice.Essays) != 1 {
		t.Fatalf("practice = %+v", c.Practice)
	}
	q := c.Practice.Quiz[0]
	if len(q.Options) != 3 || !q.Options[1].Correct || q.Options[0].Correct || q.Explain == "" {
		t.Errorf("quiz = %+v", q)
	}
	e := c.Practice.Essays[0]
	if len(e.KeyPoints) != 2 || e.KeyPoints[0] != "On password change" || e.Model == "" {
		t.Errorf("essay = %+v", e)
	}
	if len(c.Concepts) != 2 || c.Concepts[0].ID != "ui-state" || c.Concepts[0].Title != "UI state" {
		t.Errorf("concepts = %+v", c.Concepts)
	}
}

func TestParseIgnoresHeadingsAndDirectivesInFences(t *testing.T) {
	c, _ := Parse(mustRead(t, "testdata/full.md"))
	s2 := c.Modules[0].Steps[1]
	if len(s2.Directives) != 1 {
		t.Fatalf("step 2 directives = %+v, want only the real @code", s2.Directives)
	}
	if !strings.Contains(s2.What, "# this is a Kotlin comment") || !strings.Contains(s2.What, "@code not/a/directive.kt") {
		t.Errorf("fenced content lost from What: %q", s2.What)
	}
}

func TestParseDirectives(t *testing.T) {
	c, _ := Parse(mustRead(t, "testdata/full.md"))
	d := c.Modules[0].Steps[1].Directives[0]
	if d.Kind != "code" || d.Path != "app/src/main/java/com/example/login/LoginViewModel.kt" || d.Hunk != 2 {
		t.Errorf("directive = %+v", d)
	}
	if got := c.Modules[0].Steps[0].Directives[0]; got.Hunk != 0 {
		t.Errorf("file-level @code has Hunk %d, want 0", got.Hunk)
	}
	if got := c.Modules[0].Steps[1].Concepts; len(got) != 2 || got[0] != "ui-state" || got[1] != "stateflow" {
		t.Errorf("concepts = %q", got)
	}
}

const planDoc = `---
title: Plan mode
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
Replace the greeting.

@edit app/Greeting.kt

` + "```kotlin\nval greeting = \"Hi\"\n```\n\n```kotlin\nval greeting = \"Hello\"\n```\n" + `
@file app/New.kt

` + "```kotlin\nclass New\n```\n" + `
### Why
Because.
## Commit
@message feat: greet politely
@push now
### Why here
Done.
`

func TestParsePlanEditAndFile(t *testing.T) {
	c, issues := Parse([]byte(planDoc))
	if len(issues) != 0 {
		t.Fatalf("issues: %+v", issues)
	}
	ds := c.Modules[0].Steps[0].Directives
	if len(ds) != 2 {
		t.Fatalf("directives = %+v", ds)
	}
	if ds[0].Kind != "edit" || len(ds[0].Blocks) != 2 || ds[0].Blocks[1].Body != "val greeting = \"Hello\"" || ds[0].Blocks[0].Lang != "kotlin" {
		t.Errorf("edit = %+v", ds[0])
	}
	if ds[1].Kind != "file" || len(ds[1].Blocks) != 1 || ds[1].Blocks[0].Body != "class New" {
		t.Errorf("file = %+v", ds[1])
	}
	if strings.Contains(c.Modules[0].Steps[0].What, "val greeting") {
		t.Errorf("consumed fences leaked into What: %q", c.Modules[0].Steps[0].What)
	}
	if c.Modules[0].Commit.Message != "feat: greet politely" {
		t.Errorf("message = %q", c.Modules[0].Commit.Message)
	}
}

func TestParseUnknownSection(t *testing.T) {
	doc := "---\ntitle: t\nmode: build\nrepos:\n  - {name: a, base: main, branch: b}\n---\n# Overview\nx\n# Setup\ny\n# Appendix\nz\n"
	_, issues := Parse([]byte(doc))
	if !hasCode(issues, "unknown-section") {
		t.Fatalf("issues = %+v, want unknown-section", issues)
	}
}

func TestParseNoFrontmatter(t *testing.T) {
	_, issues := Parse([]byte("# Overview\nx\n"))
	if !hasCode(issues, "frontmatter") {
		t.Fatalf("issues = %+v, want frontmatter", issues)
	}
}

func TestParseBadDirective(t *testing.T) {
	doc := "---\ntitle: t\nmode: build\nrepos:\n  - {name: a, base: main, branch: b}\n---\n# Overview\n@screne x.png typo\n@Composable is prose\n# Setup\ny\n"
	c, issues := Parse([]byte(doc))
	if !hasCode(issues, "bad-directive") {
		t.Fatalf("issues = %+v, want bad-directive", issues)
	}
	if !strings.Contains(c.Overview.Markdown, "@Composable is prose") {
		t.Errorf("capitalized @word must stay prose: %q", c.Overview.Markdown)
	}
}

func TestParseCheckIsVerifyAlias(t *testing.T) {
	doc := "---\ntitle: t\nmode: build\nrepos:\n  - {name: a, base: main, branch: b}\n---\n# Module: M\n## Step: S\n### What\nw\n### Why\ny\n### Check\nrun tests\n"
	c, issues := Parse([]byte(doc))
	if len(issues) != 0 {
		t.Fatalf("issues: %+v", issues)
	}
	if c.Modules[0].Steps[0].Verify != "run tests" {
		t.Fatalf("Verify = %q", c.Modules[0].Steps[0].Verify)
	}
}

func TestCourseFormatExampleParses(t *testing.T) {
	b := mustRead(t, "../../skill/references/course-format.md")
	doc := string(b)
	start := strings.Index(doc, "````markdown\n---")
	if start < 0 {
		t.Fatal("example not found in course-format.md")
	}
	rest := doc[start+len("````markdown\n"):]
	end := strings.Index(rest, "\n````")
	c, issues := Parse([]byte(rest[:end+1]))
	if len(issues) != 0 {
		t.Fatalf("the documented example has issues: %+v", issues)
	}
	if len(c.Modules) != 2 || c.Practice == nil || len(c.Concepts) != 2 {
		t.Fatalf("example parsed into %d modules", len(c.Modules))
	}
}
