package course

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/deffaalaika/shifu/internal/reference"
)

var conceptIDRe = regexp.MustCompile(`^[a-z0-9][a-z0-9-]*$`)

type validator struct {
	issues []Issue
}

func (v *validator) add(line int, code, format string, a ...any) {
	v.issues = append(v.issues, Issue{Line: line, Code: code, Msg: fmt.Sprintf(format, a...)})
}

func blank(s string) bool { return strings.TrimSpace(s) == "" }

// Validate checks a parsed course against the rules of the course format. ref holds the
// reference commits (build mode; nil in plan mode), known the concept ids already in the
// registry, and assetsDir the project's assets folder ("" skips the screenshot check).
func Validate(c *Course, ref *reference.Reference, known map[string]bool, assetsDir string) []Issue {
	v := &validator{}
	v.front(c)
	if blank(c.Overview.Markdown) {
		v.add(c.Overview.Line, "no-overview", "# Overview is missing or empty")
	}
	if blank(c.Setup.Markdown) {
		v.add(c.Setup.Line, "no-setup", "# Setup is missing or empty")
	}
	if len(c.Modules) == 0 {
		v.add(0, "no-modules", "the course has no # Module: sections")
	}
	repos := map[string]bool{}
	for _, r := range c.Front.Repos {
		repos[r.Name] = true
	}
	for _, m := range c.Modules {
		v.module(c, m, repos)
	}
	v.lastPush(c)
	if c.Front.Mode == "build" {
		v.coverage(c, ref)
	}
	v.concepts(c, known)
	v.practice(c)
	v.screens(c, assetsDir)
	return v.issues
}

func (v *validator) front(c *Course) {
	if blank(c.Front.Title) {
		v.add(1, "front-title", "frontmatter needs a title")
	}
	if c.Front.Mode != "build" && c.Front.Mode != "plan" {
		v.add(1, "front-mode", "frontmatter mode must be build or plan, got %q", c.Front.Mode)
	}
	if len(c.Front.Repos) == 0 {
		v.add(1, "front-repos", "frontmatter needs at least one repo (name, base, branch)")
	}
	seen := map[string]bool{}
	for _, r := range c.Front.Repos {
		if blank(r.Name) || blank(r.Base) || blank(r.Branch) {
			v.add(1, "front-repos", "repo %q needs name, base and branch", r.Name)
		}
		if seen[r.Name] {
			v.add(1, "front-repos", "repo %q is listed twice", r.Name)
		}
		seen[r.Name] = true
	}
}

func (v *validator) module(c *Course, m Module, repos map[string]bool) {
	if !repos[m.Repo] {
		v.add(m.Line, "unknown-repo", "module %q uses repo %q, which the frontmatter does not list", m.Title, m.Repo)
	}
	for _, s := range m.Steps {
		if blank(s.What) {
			v.add(s.Line, "step-what", "step %q needs ### What", s.Title)
		}
		if blank(s.Why) {
			v.add(s.Line, "step-why", "step %q needs ### Why", s.Title)
		}
		for _, d := range s.Directives {
			v.directiveMode(c.Front.Mode, d)
		}
	}
	if m.Commit == nil {
		v.add(m.Line, "no-commit", "module %q needs a ## Commit section", m.Title)
		return
	}
	if blank(m.Commit.WhyHere) {
		v.add(m.Commit.Line, "commit-why", "commit of module %q needs ### Why here", m.Title)
	}
	if m.Commit.Push == "" {
		v.add(m.Commit.Line, "commit-push", "commit of module %q needs @push now or @push later", m.Title)
	}
	if c.Front.Mode == "plan" && blank(m.Commit.Message) {
		v.add(m.Commit.Line, "commit-message", "plan mode: commit of module %q needs @message <subject>", m.Title)
	}
	if c.Front.Mode == "build" && !blank(m.Commit.Message) {
		v.add(m.Commit.Line, "commit-message-build", "build mode: remove @message; the subject comes from the verified reference commit")
	}
}

func (v *validator) directiveMode(mode string, d Directive) {
	build := d.Kind == "code" || d.Kind == "generated"
	plan := d.Kind == "file" || d.Kind == "edit"
	if mode == "build" && plan {
		v.add(d.Line, "directive-mode", "@%s is for plan mode; build mode shows code with @code", d.Kind)
	}
	if mode == "plan" && build {
		v.add(d.Line, "directive-mode", "@%s needs reference commits; plan mode uses @file or @edit", d.Kind)
	}
	if mode == "plan" {
		if d.Kind == "file" && len(d.Blocks) != 1 {
			v.add(d.Line, "directive-blocks", "@file %s must be followed by one fenced block", d.Path)
		}
		if d.Kind == "edit" && len(d.Blocks) != 2 {
			v.add(d.Line, "directive-blocks", "@edit %s must be followed by two fenced blocks (find, then replace)", d.Path)
		}
	}
}

func (v *validator) lastPush(c *Course) {
	last := map[string]Module{}
	for _, m := range c.Modules {
		last[m.Repo] = m
	}
	for repo, m := range last {
		if m.Commit != nil && m.Commit.Push != "" && m.Commit.Push != "now" {
			v.add(m.Commit.Line, "last-push", "the last module of repo %q must @push now, or the branch is never pushed", repo)
		}
	}
}

type coverKey struct {
	path string
	hunk int // 0 = whole-file item (added, renamed without hunks, binary, deleted)
}

func (v *validator) coverage(c *Course, ref *reference.Reference) {
	byRepo := map[string][]Module{}
	for _, m := range c.Modules {
		byRepo[m.Repo] = append(byRepo[m.Repo], m)
	}
	for _, r := range c.Front.Repos {
		mods := byRepo[r.Name]
		var rr reference.Repo
		ok := false
		if ref != nil {
			rr, ok = ref.Repos[r.Name]
		}
		if !ok {
			if len(mods) > 0 {
				v.add(mods[0].Line, "module-count", "no reference commits for repo %q: run `shifu project extract` first", r.Name)
			}
			continue
		}
		if len(mods) != len(rr.Commits) {
			v.add(0, "module-count", "repo %q has %d modules but %d reference commits; each module is one commit", r.Name, len(mods), len(rr.Commits))
			continue
		}
		for i, m := range mods {
			v.moduleCoverage(m, rr.Commits[i], i+1)
		}
	}
}

func (v *validator) moduleCoverage(m Module, commit reference.Commit, k int) {
	files := map[string]reference.File{}
	need := map[coverKey]string{} // key -> kind of item, for messages
	for _, f := range commit.Files {
		files[f.Path] = f
		switch {
		case f.Binary && f.Status != "deleted":
			need[coverKey{f.Path, 0}] = "binary"
		case f.Status == "deleted":
			need[coverKey{f.Path, 0}] = "deleted"
		case len(f.Hunks) == 0:
			need[coverKey{f.Path, 0}] = "file"
		default:
			for h := range f.Hunks {
				need[coverKey{f.Path, h + 1}] = "hunk"
			}
		}
	}
	covered := map[coverKey]bool{}
	mark := func(d Directive, key coverKey) {
		if covered[key] {
			v.add(d.Line, "duplicate", "%s is already shown earlier in this module", describe(key))
		}
		covered[key] = true
	}
	for _, s := range m.Steps {
		for _, d := range s.Directives {
			f, exists := files[d.Path]
			switch d.Kind {
			case "code":
				if !exists || f.Binary || f.Status == "deleted" {
					v.add(d.Line, "unknown-path", "commit %d (%s) has no text change to %s", k, short(commit.SHA), d.Path)
					continue
				}
				if d.Hunk > 0 {
					if d.Hunk > len(f.Hunks) {
						v.add(d.Line, "hunk-range", "%s has %d hunks in commit %d; #%d does not exist", d.Path, len(f.Hunks), k, d.Hunk)
						continue
					}
					mark(d, coverKey{d.Path, d.Hunk})
					continue
				}
				if len(f.Hunks) == 0 {
					mark(d, coverKey{d.Path, 0})
				} else {
					for h := range f.Hunks {
						mark(d, coverKey{d.Path, h + 1})
					}
				}
			case "generated":
				if !exists || f.Status == "deleted" {
					v.add(d.Line, "unknown-path", "commit %d (%s) does not add or change %s", k, short(commit.SHA), d.Path)
					continue
				}
				// A generated file (binary, or text such as a lockfile) is produced by a
				// command, never pasted: it covers the whole file, hunks included.
				if len(f.Hunks) == 0 {
					mark(d, coverKey{d.Path, 0})
				} else {
					for h := range f.Hunks {
						mark(d, coverKey{d.Path, h + 1})
					}
				}
			case "delete":
				if !exists || f.Status != "deleted" {
					v.add(d.Line, "unknown-path", "commit %d (%s) does not delete %s", k, short(commit.SHA), d.Path)
					continue
				}
				mark(d, coverKey{d.Path, 0})
			}
		}
	}
	for key, kind := range need {
		if covered[key] {
			continue
		}
		switch kind {
		case "binary":
			v.add(m.Line, "binary-needs-generated", "module %q: binary file %s needs @generated and a step that produces it", m.Title, key.path)
		case "deleted":
			v.add(m.Line, "delete-needs-directive", "module %q: deleted file %s needs @delete", m.Title, key.path)
		default:
			v.add(m.Line, "uncovered", "module %q never shows %s from commit %d", m.Title, describe(key), k)
		}
	}
}

func describe(k coverKey) string {
	if k.hunk == 0 {
		return k.path
	}
	return fmt.Sprintf("%s#%d", k.path, k.hunk)
}

func short(sha string) string {
	if len(sha) > 7 {
		return sha[:7]
	}
	return sha
}

func (v *validator) concepts(c *Course, known map[string]bool) {
	defined := map[string]bool{}
	for _, d := range c.Concepts {
		if !conceptIDRe.MatchString(d.ID) {
			v.add(d.Line, "bad-concept", "concept id %q must be lowercase letters, digits and dashes", d.ID)
		}
		defined[d.ID] = true
	}
	for _, m := range c.Modules {
		for _, s := range m.Steps {
			for _, id := range s.Concepts {
				if !defined[id] && !known[id] {
					v.add(s.Line, "unknown-concept", "concept %q is neither defined in # Concepts nor known from earlier projects", id)
				}
			}
		}
	}
}

func (v *validator) practice(c *Course) {
	if !c.Front.Practice {
		return
	}
	p := c.Practice
	if p == nil || len(p.Quiz)+len(p.Essays) == 0 {
		v.add(0, "practice-empty", "practice: true needs a # Practice section with at least one quiz or essay")
		return
	}
	for _, q := range p.Quiz {
		if len(q.Options) < 2 {
			v.add(q.Line, "quiz-options", "quiz needs at least two options")
		}
		correct := 0
		for _, o := range q.Options {
			if o.Correct {
				correct++
			}
		}
		if correct != 1 {
			v.add(q.Line, "quiz-correct", "quiz needs exactly one correct option, found %d", correct)
		}
		if blank(q.Explain) {
			v.add(q.Line, "quiz-explain", "quiz needs ### Explain")
		}
	}
	for _, e := range p.Essays {
		if len(e.KeyPoints) == 0 {
			v.add(e.Line, "essay-keypoints", "essay needs ### Key points with at least one bullet")
		}
		if blank(e.Model) {
			v.add(e.Line, "essay-model", "essay needs ### Model answer")
		}
	}
}

func (v *validator) screens(c *Course, assetsDir string) {
	if assetsDir == "" {
		return
	}
	for _, sec := range []Section{c.Overview, c.Setup} {
		for _, s := range sec.Screens {
			clean := filepath.Clean(s.File)
			if filepath.IsAbs(clean) || strings.HasPrefix(clean, "..") {
				v.add(sec.Line, "screen-missing", "screenshot %q must be a file inside the project's assets folder", s.File)
				continue
			}
			if _, err := os.Stat(filepath.Join(assetsDir, clean)); err != nil {
				v.add(sec.Line, "screen-missing", "screenshot %q not found in %s", s.File, assetsDir)
			}
		}
	}
}
