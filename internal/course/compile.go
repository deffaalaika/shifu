package course

import (
	"fmt"
	"strings"

	"github.com/deffaalaika/shifu/internal/gitx"
	"github.com/deffaalaika/shifu/internal/reference"
)

// Meta carries what Compile needs from outside course.md.
type Meta struct {
	ID        string
	Status    string
	CreatedAt string
	Screens   map[string]string // screenshot file -> web path relative to the project folder
}

type compiler struct {
	c      *Course
	ref    *reference.Reference
	p      *Project
	pushed map[string]bool
}

// Compile turns a validated course into the website's project JSON. Call Validate first:
// Compile assumes every reference it follows exists.
func Compile(c *Course, ref *reference.Reference, m Meta) (*Project, error) {
	p := &Project{
		Schema: 1, ID: m.ID, Title: c.Front.Title, Mode: c.Front.Mode, Language: c.Front.Language,
		Status: m.Status, CreatedAt: m.CreatedAt, Repos: c.Front.Repos,
		Overview: section(c.Overview, m.Screens), Setup: section(c.Setup, m.Screens),
		Concepts: []PConcept{}, Files: map[string]PFile{}, Modules: []PModule{},
	}
	cp := &compiler{c: c, ref: ref, p: p, pushed: map[string]bool{}}
	perRepo := map[string]int{}
	for i, mod := range c.Modules {
		perRepo[mod.Repo]++
		pm, err := cp.module(i+1, perRepo[mod.Repo], mod)
		if err != nil {
			return nil, err
		}
		p.Modules = append(p.Modules, pm)
		p.Total += len(pm.Steps)
	}
	if c.PR != nil {
		p.PR = &PPR{Title: c.PR.Title, BodyHTML: Markdown(c.PR.Body), BodyText: c.PR.Body}
	}
	if c.Practice != nil {
		p.Practice = practice(c.Practice)
	}
	for _, d := range c.Concepts {
		p.Concepts = append(p.Concepts, PConcept{ID: d.ID, Title: d.Title, HTML: Markdown(d.Body)})
	}
	return p, nil
}

func section(s Section, screens map[string]string) HTMLSection {
	out := HTMLSection{HTML: Markdown(s.Markdown)}
	for _, sc := range s.Screens {
		src := "assets/" + sc.File
		if w, ok := screens[sc.File]; ok {
			src = w
		}
		out.Screens = append(out.Screens, PScreen{Src: src, Caption: sc.Caption})
	}
	return out
}

func (cp *compiler) commitFor(repo string, k int) (*reference.Commit, error) {
	if cp.c.Front.Mode != "build" {
		return nil, nil
	}
	if cp.ref == nil {
		return nil, fmt.Errorf("build mode needs reference commits")
	}
	r, ok := cp.ref.Repos[repo]
	if !ok || k > len(r.Commits) {
		return nil, fmt.Errorf("no reference commit %d for repo %q", k, repo)
	}
	return &r.Commits[k-1], nil
}

func (cp *compiler) module(i, k int, m Module) (PModule, error) {
	commit, err := cp.commitFor(m.Repo, k)
	if err != nil {
		return PModule{}, err
	}
	pm := PModule{ID: fmt.Sprintf("m%d", i), Index: i, Title: m.Title, Repo: m.Repo, GoalHTML: Markdown(m.Goal)}
	for j, s := range m.Steps {
		ps := PStep{
			ID: fmt.Sprintf("m%ds%d", i, j+1), Index: j + 1, Title: s.Title,
			WhatHTML: Markdown(s.What), WhyHTML: Markdown(s.Why),
			VerifyHTML: Markdown(s.Verify), WatchHTML: Markdown(s.Watch), Concepts: s.Concepts,
		}
		for _, d := range s.Directives {
			ps.Blocks = append(ps.Blocks, cp.blocks(d, commit, m.Repo, k, i, j+1)...)
		}
		pm.Steps = append(pm.Steps, ps)
	}
	for _, q := range m.Reviewer {
		pm.Reviewer = append(pm.Reviewer, PQA{QHTML: inline(q.Q), AHTML: Markdown(q.A)})
	}
	pm.Commit = cp.commit(m, commit)
	return pm, nil
}

func fileIn(c *reference.Commit, path string) *reference.File {
	if c == nil {
		return nil
	}
	for i := range c.Files {
		if c.Files[i].Path == path {
			return &c.Files[i]
		}
	}
	return nil
}

func (cp *compiler) blocks(d Directive, commit *reference.Commit, repo string, k, mi, si int) []Block {
	switch d.Kind {
	case "delete":
		return []Block{{Kind: "delete", Path: d.Path, Command: "git rm " + shellQuote(d.Path)}}
	case "generated":
		return []Block{{Kind: "generated", Path: d.Path}}
	case "file":
		key := fmt.Sprintf("plan/m%d/s%d/%s", mi, si, d.Path)
		lang := fenceLang(d, 0)
		cp.addFile(key, d.Path, lang, d.Blocks[0].Body+"\n")
		return []Block{{Kind: "file", Path: d.Path, Lang: lang, Copy: d.Blocks[0].Body + "\n", FileRef: key}}
	case "edit":
		lang := fenceLang(d, 0)
		find, repl := d.Blocks[0].Body, d.Blocks[1].Body
		var rows []Row
		hlOld, hlNew := Highlight(lang, find), Highlight(lang, repl)
		for _, h := range hlOld {
			rows = append(rows, Row{Op: "-", HTML: h})
		}
		for _, h := range hlNew {
			rows = append(rows, Row{Op: "+", HTML: h})
		}
		return []Block{{Kind: "edit", Path: d.Path, Lang: lang, Rows: rows, Copy: repl, CopyOld: find}}
	}
	// @code in build mode
	f := fileIn(commit, d.Path)
	if f == nil {
		return nil
	}
	key := fmt.Sprintf("%s/%d/%s", repo, k, f.Path)
	cp.addFile(key, f.Path, f.Lang, f.New)
	if f.Status == "added" || len(f.Hunks) == 0 {
		var out []Block
		if f.Status == "renamed" {
			out = append(out, renameBlock(f))
		} else {
			out = append(out, Block{Kind: "file", Path: f.Path, Lang: f.Lang, Copy: f.New, FileRef: key})
		}
		return out
	}
	var out []Block
	if f.Status == "renamed" && d.Hunk <= 1 {
		out = append(out, renameBlock(f))
	}
	hlOld, hlNew := Highlight(f.Lang, f.Old), Highlight(f.Lang, f.New)
	ambiguous := map[int]bool{}
	for _, a := range f.Ambiguous {
		ambiguous[a] = true
	}
	for h, hunk := range f.Hunks {
		if d.Hunk > 0 && d.Hunk != h+1 {
			continue
		}
		b := diffBlock(hunk, hlOld, hlNew)
		b.Path, b.OldPath, b.Lang, b.FileRef, b.Ambiguous = f.Path, f.OldPath, f.Lang, key, ambiguous[h]
		out = append(out, b)
	}
	return out
}

func renameBlock(f *reference.File) Block {
	return Block{Kind: "rename", Path: f.Path, OldPath: f.OldPath, Command: "git mv " + shellQuote(f.OldPath) + " " + shellQuote(f.Path)}
}

func fenceLang(d Directive, i int) string {
	if i < len(d.Blocks) && d.Blocks[i].Lang != "" {
		return d.Blocks[i].Lang
	}
	return reference.LangFor(d.Path)
}

func (cp *compiler) addFile(key, path, lang, text string) {
	if _, ok := cp.p.Files[key]; ok {
		return
	}
	cp.p.Files[key] = PFile{Path: path, Lang: lang, Lines: Highlight(lang, text), Text: text}
}

func line(hl []string, n int) string {
	if n >= 1 && n <= len(hl) {
		return hl[n-1]
	}
	return ""
}

func diffBlock(h gitx.Hunk, hlOld, hlNew []string) Block {
	b := Block{Kind: "diff", StartLine: h.OldStart}
	o, n := h.OldStart, h.NewStart
	var copyNew, copyOld []string
	for _, l := range h.Lines {
		switch l.Op {
		case ' ':
			b.Rows = append(b.Rows, Row{Op: " ", Old: o, New: n, HTML: line(hlNew, n)})
			copyNew, copyOld = append(copyNew, l.Text), append(copyOld, l.Text)
			o, n = o+1, n+1
		case '-':
			b.Rows = append(b.Rows, Row{Op: "-", Old: o, HTML: line(hlOld, o)})
			copyOld = append(copyOld, l.Text)
			o++
		case '+':
			b.Rows = append(b.Rows, Row{Op: "+", New: n, HTML: line(hlNew, n)})
			copyNew = append(copyNew, l.Text)
			n++
		}
	}
	b.Copy, b.CopyOld = strings.Join(copyNew, "\n"), strings.Join(copyOld, "\n")
	return b
}

func (cp *compiler) commit(m Module, commit *reference.Commit) PCommit {
	pc := PCommit{}
	if m.Commit == nil {
		return pc
	}
	pc.WhyHTML = Markdown(m.Commit.WhyHere)
	pc.Subject = m.Commit.Message
	if commit != nil {
		if pc.Subject == "" {
			pc.Subject = commit.Subject
		}
		pc.Body = commit.Body
		for _, f := range commit.Files {
			if f.Status != "deleted" {
				pc.Paths = append(pc.Paths, f.Path)
			}
		}
	} else {
		seen := map[string]bool{}
		for _, s := range m.Steps {
			for _, d := range s.Directives {
				if d.Kind != "delete" && !seen[d.Path] {
					seen[d.Path] = true
					pc.Paths = append(pc.Paths, d.Path)
				}
			}
		}
	}
	if len(pc.Paths) > 0 {
		quoted := make([]string, len(pc.Paths))
		for i, p := range pc.Paths {
			quoted[i] = shellQuote(p)
		}
		pc.Commands = append(pc.Commands, "git add "+strings.Join(quoted, " "))
	}
	cmd := "git commit -m " + singleQuote(pc.Subject)
	if pc.Body != "" {
		cmd += " -m " + singleQuote(pc.Body)
	}
	pc.Commands = append(pc.Commands, cmd)

	pc.Push = PPush{When: m.Commit.Push, WhyHTML: Markdown(m.Commit.PushWhy)}
	if m.Commit.Push == "now" {
		if cp.pushed[m.Repo] {
			pc.Push.Command = "git push"
		} else {
			pc.Push.Command = "git push -u origin " + shellQuote(cp.branch(m.Repo))
			cp.pushed[m.Repo] = true
		}
	}
	return pc
}

func (cp *compiler) branch(repo string) string {
	for _, r := range cp.c.Front.Repos {
		if r.Name == repo {
			return r.Branch
		}
	}
	return ""
}

func singleQuote(s string) string {
	return "'" + strings.ReplaceAll(s, "'", `'\''`) + "'"
}

func practice(p *Practice) *PPractice {
	out := &PPractice{}
	for _, q := range p.Quiz {
		pq := PQuiz{QHTML: Markdown(q.Q), ExplainHTML: Markdown(q.Explain), Answer: -1}
		for i, o := range q.Options {
			pq.Options = append(pq.Options, inline(o.Text))
			if o.Correct {
				pq.Answer = i
			}
		}
		out.Quiz = append(out.Quiz, pq)
	}
	for _, e := range p.Essays {
		pe := PEssay{QHTML: Markdown(e.Q), ModelHTML: Markdown(e.Model)}
		for _, k := range e.KeyPoints {
			pe.KeyPoints = append(pe.KeyPoints, inline(k))
		}
		out.Essays = append(out.Essays, pe)
	}
	return out
}
