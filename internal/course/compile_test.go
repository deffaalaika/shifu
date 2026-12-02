package course

import (
	"strconv"
	"strings"
	"testing"

	"github.com/deffaalaika/shifu/internal/gitx"
	"github.com/deffaalaika/shifu/internal/reference"
)

const twoModules = `---
title: Two modules
mode: build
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
## Step: Change A
### What
Change **A**.
@code A.kt
@code B.kt
### Why
w
## Commit
@push now
### Why here
h
# Module: Two
## Step: Change C
### What
c
@code C.kt
### Why
w
## Commit
@push now
### Why here
h
`

func twoModuleRef() *reference.Reference {
	diff := gitx.Hunk{OldStart: 1, OldLines: 3, NewStart: 1, NewLines: 3, Lines: []gitx.Line{
		{Op: ' ', Text: "a"}, {Op: '-', Text: "b"}, {Op: '+', Text: "c"}, {Op: ' ', Text: "d"},
	}}
	return &reference.Reference{Schema: 1, Repos: map[string]reference.Repo{"app": {Base: "base", Commits: []reference.Commit{
		{SHA: "c1", Subject: "feat: change A", Body: "Longer reason.", Files: []reference.File{
			{Path: "A.kt", Status: "modified", Lang: "kotlin", Old: "a\nb\nd\n", New: "a\nc\nd\n", Hunks: []gitx.Hunk{diff}},
			{Path: "B.kt", Status: "added", Lang: "kotlin", New: "class B\n"},
		}},
		{SHA: "c2", Subject: "feat: change C", Files: []reference.File{
			{Path: "C.kt", Status: "modified", Lang: "kotlin", Old: "a\nb\nd\n", New: "a\nc\nd\n", Hunks: []gitx.Hunk{diff}},
		}},
	}}}}
}

func compileTwo(t *testing.T) *Project {
	t.Helper()
	c, issues := Parse([]byte(twoModules))
	if len(issues) != 0 {
		t.Fatalf("parse issues: %+v", issues)
	}
	ref := twoModuleRef()
	if issues := Validate(c, ref, nil, ""); len(issues) != 0 {
		t.Fatalf("validate issues: %+v", issues)
	}
	p, err := Compile(c, ref, Meta{ID: "2026-12-02-two", Status: "active", CreatedAt: "2026-12-02T00:00:00Z"})
	if err != nil {
		t.Fatal(err)
	}
	return p
}

func TestCompileDiffRows(t *testing.T) {
	p := compileTwo(t)
	if p.Total != 2 || p.Modules[0].ID != "m1" || p.Modules[0].Steps[0].ID != "m1s1" {
		t.Fatalf("ids/total wrong: total=%d", p.Total)
	}
	blocks := p.Modules[0].Steps[0].Blocks
	if len(blocks) != 2 {
		t.Fatalf("blocks = %d, want 2", len(blocks))
	}
	d := blocks[0]
	if d.Kind != "diff" || d.Path != "A.kt" || d.StartLine != 1 {
		t.Fatalf("diff block = %+v", d)
	}
	var ops, olds, news []string
	for _, r := range d.Rows {
		ops = append(ops, r.Op)
		olds = append(olds, itoa(r.Old))
		news = append(news, itoa(r.New))
	}
	if strings.Join(ops, "") != " -+ " || strings.Join(olds, ",") != "1,2,0,3" || strings.Join(news, ",") != "1,0,2,3" {
		t.Errorf("rows ops=%q old=%v new=%v", strings.Join(ops, ""), olds, news)
	}
	if d.Copy != "a\nc\nd" || d.CopyOld != "a\nb\nd" {
		t.Errorf("copy = %q / %q", d.Copy, d.CopyOld)
	}
	if _, ok := p.Files[d.FileRef]; !ok {
		t.Errorf("whole-file ref %q missing from Files", d.FileRef)
	}
	f := blocks[1]
	if f.Kind != "file" || f.Copy != "class B\n" || len(p.Files[f.FileRef].Lines) != 1 {
		t.Errorf("added-file block = %+v", f)
	}
	if !strings.Contains(p.Modules[0].Steps[0].WhatHTML, "<strong>A</strong>") {
		t.Errorf("what html = %q", p.Modules[0].Steps[0].WhatHTML)
	}
}

func itoa(n int) string { return strconv.Itoa(n) }

func TestCompileCommitAndPush(t *testing.T) {
	p := compileTwo(t)
	c1, c2 := p.Modules[0].Commit, p.Modules[1].Commit
	if c1.Subject != "feat: change A" || c1.Body != "Longer reason." {
		t.Errorf("c1 = %+v", c1)
	}
	want := []string{"git add A.kt B.kt", "git commit -m 'feat: change A' -m 'Longer reason.'"}
	if strings.Join(c1.Commands, "|") != strings.Join(want, "|") {
		t.Errorf("c1 commands = %q", c1.Commands)
	}
	if c1.Push.Command != "git push -u origin feat/x" || c2.Push.Command != "git push" {
		t.Errorf("push commands = %q, %q", c1.Push.Command, c2.Push.Command)
	}
}

func TestShellQuote(t *testing.T) {
	cases := map[string]string{"A.kt": "A.kt", "a b.kt": "'a b.kt'", "it's": `'it'\''s'`}
	for in, want := range cases {
		if got := shellQuote(in); got != want {
			t.Errorf("shellQuote(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestMarkdownEscapesRawHTML(t *testing.T) {
	out := Markdown("Hello <script>alert(1)</script>\n\n<div onclick=x>hi</div>")
	if strings.Contains(out, "<script") || strings.Contains(out, "onclick") {
		t.Fatalf("raw HTML leaked: %q", out)
	}
}

func TestMarkdownHighlightsFences(t *testing.T) {
	out := Markdown("```kotlin\nval x = 1\n```")
	if !strings.Contains(out, `class="`) {
		t.Fatalf("fenced code not highlighted: %q", out)
	}
}

func TestHighlightLineCount(t *testing.T) {
	code := "class A {\n    val s = \"multi\nline\"\n}\n"
	lines := Highlight("kotlin", code)
	if len(lines) != 4 {
		t.Fatalf("got %d lines, want 4", len(lines))
	}
	if !strings.Contains(strings.Join(lines, ""), `class="`) {
		t.Fatal("no highlighting classes")
	}
	if !strings.Contains(lines[0], "class") || strings.Contains(lines[0], "\n") {
		t.Fatalf("line 0 = %q", lines[0])
	}
}

func TestHighlightEscapes(t *testing.T) {
	lines := Highlight("text", "<b>&</b>")
	if lines[0] != "&lt;b&gt;&amp;&lt;/b&gt;" {
		t.Fatalf("got %q", lines[0])
	}
}
