package cli

import (
	"errors"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/deffaalaika/shifu/internal/course"
	"github.com/deffaalaika/shifu/internal/fsx"
	"github.com/deffaalaika/shifu/internal/gitx"
	"github.com/deffaalaika/shifu/internal/pipeline"
	"github.com/deffaalaika/shifu/internal/profile"
	"github.com/deffaalaika/shifu/internal/reference"
	"github.com/deffaalaika/shifu/internal/store"
	"github.com/deffaalaika/shifu/internal/welcome"
)

// now is replaceable in tests.
var now = time.Now

type sub struct {
	summary string
	run     func(e *env, args []string) int
}

func dispatch(e *env, name string, subs map[string]sub, args []string) int {
	if len(args) == 0 || args[0] == "help" {
		keys := make([]string, 0, len(subs))
		for k := range subs {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		fmt.Fprintf(e.stdout, "usage: shifu %s <subcommand>\n\n", name)
		for _, k := range keys {
			fmt.Fprintf(e.stdout, "  %-10s %s\n", k, subs[k].summary)
		}
		if len(args) == 0 {
			return 1
		}
		return 0
	}
	s, ok := subs[args[0]]
	if !ok {
		return fail(e, "unknown subcommand %q for %s", args[0], name)
	}
	return s.run(e, args[1:])
}

// parse parses flags and rejects leftover arguments, so `--copy a b` fails loudly instead
// of silently dropping "b".
func parse(e *env, fs *flag.FlagSet, args []string) bool {
	if fs.Parse(args) != nil {
		return false
	}
	if fs.NArg() > 0 {
		fail(e, "unexpected argument %q (separate several values with commas)", fs.Arg(0))
		return false
	}
	return true
}

func flags(e *env, name string) *flag.FlagSet {
	fs := flag.NewFlagSet(name, flag.ContinueOnError)
	fs.SetOutput(e.stderr)
	return fs
}

func need(e *env, vals map[string]string) bool {
	for k, v := range vals {
		if v == "" {
			fail(e, "missing --%s", k)
			return false
		}
	}
	return true
}

func projectSubs() map[string]sub {
	return map[string]sub{
		"new":      {"create a draft project and its course.md skeleton", projectNew},
		"extract":  {"snapshot reference commits from a clone", projectExtract},
		"outline":  {"list reference commits, files and hunks for writing @code lines", projectOutline},
		"compile":  {"validate course.md and build project.json", projectCompile},
		"publish":  {"compile and show the project on the website", projectPublish},
		"list":     {"list projects (--all includes drafts)", projectList},
		"progress": {"where the developer is in a project", projectProgress},
		"qa":       {"save an answer under a step on the website", projectQA},
		"done":     {"mark a project done", projectDone},
		"welcome":  {"publish the built-in welcome page", projectWelcome},
	}
}

func runProject(e *env, args []string) int { return dispatch(e, "project", projectSubs(), args) }

func projectNew(e *env, args []string) int {
	fs := flags(e, "project new")
	title := fs.String("title", "", "project title")
	mode := fs.String("mode", "build", "build or plan")
	repo := fs.String("repo", "", "repository name, as in the profile")
	base := fs.String("base", "main", "base branch")
	branch := fs.String("branch", "", "branch the developer will create")
	lang := fs.String("language", "en", "course language")
	if !parse(e, fs, args) || !need(e, map[string]string{"title": *title, "repo": *repo}) {
		return 1
	}
	if *mode != "build" && *mode != "plan" {
		return fail(e, "--mode must be build or plan")
	}
	// The profile decides each repo's mode (a company may forbid AI-written code); --mode
	// may only repeat it.
	modeSet := false
	fs.Visit(func(f *flag.Flag) { modeSet = modeSet || f.Name == "mode" })
	if p, err := answersPath(); err == nil {
		if a, err := profile.Load(p); err == nil {
			for _, r := range a.Repos {
				if r.Name != *repo || r.Mode == "" {
					continue
				}
				if modeSet && r.Mode != *mode {
					return fail(e, "repo %s is in %s mode in your profile; drop --mode or change the profile with /shifu-setup edit repos", *repo, r.Mode)
				}
				*mode = r.Mode
			}
		}
	}
	id, dir, err := store.NewProject(*title, *mode, now())
	if err != nil {
		return fail(e, "%v", err)
	}
	if *branch == "" {
		*branch = "feat/" + store.Slugify(*title)
	}
	skeleton := fmt.Sprintf("---\ntitle: %s\nmode: %s\nlanguage: %s\npractice: false\nrepos:\n  - name: %s\n    base: %s\n    branch: %s\n---\n",
		yamlString(*title), *mode, *lang, *repo, *base, *branch)
	coursePath := filepath.Join(dir, "course.md")
	if err := fsx.WriteFileAtomic(coursePath, []byte(skeleton), 0o600); err != nil {
		return fail(e, "%v", err)
	}
	JSON(e.stdout, map[string]string{"id": id, "dir": dir, "course": coursePath})
	return 0
}

func yamlString(s string) string {
	return `"` + strings.NewReplacer(`\`, `\\`, `"`, `\"`).Replace(s) + `"`
}

func projectExtract(e *env, args []string) int {
	fs := flags(e, "project extract")
	id := fs.String("id", "", "project id")
	repo := fs.String("repo", "", "repository name as in course.md")
	clone := fs.String("clone", "", "path of the reference clone")
	base := fs.String("base", "", "base commit")
	head := fs.String("head", "HEAD", "last reference commit")
	if !parse(e, fs, args) || !need(e, map[string]string{"id": *id, "repo": *repo, "clone": *clone, "base": *base}) {
		return 1
	}
	dir, err := store.ProjectDir(*id)
	if err != nil {
		return fail(e, "%v", err)
	}
	r, err := reference.Extract(*clone, *base, *head)
	if err != nil {
		return fail(e, "%v", err)
	}
	path := filepath.Join(dir, "reference.json")
	ref, err := reference.Load(path)
	if errors.Is(err, os.ErrNotExist) {
		ref = &reference.Reference{Schema: 1, Repos: map[string]reference.Repo{}}
	} else if err != nil {
		return fail(e, "%v", err)
	}
	ref.Repos[*repo] = r
	if err := ref.Save(path); err != nil {
		return fail(e, "%v", err)
	}
	files := 0
	for _, c := range r.Commits {
		files += len(c.Files)
	}
	JSON(e.stdout, map[string]any{"repo": *repo, "commits": len(r.Commits), "files": files})
	return 0
}

type outlineHunk struct {
	Index    int    `json:"index"`
	OldStart int    `json:"oldStart"`
	NewStart int    `json:"newStart"`
	Preview  string `json:"preview"`
}

type outlineFile struct {
	Path      string        `json:"path"`
	OldPath   string        `json:"oldPath,omitempty"`
	Status    string        `json:"status"`
	Binary    bool          `json:"binary,omitempty"`
	Ambiguous []int         `json:"ambiguous,omitempty"`
	Hunks     []outlineHunk `json:"hunks,omitempty"`
}

type outlineCommit struct {
	Commit  int           `json:"commit"`
	SHA     string        `json:"sha"`
	Subject string        `json:"subject"`
	Files   []outlineFile `json:"files"`
}

func projectOutline(e *env, args []string) int {
	fs := flags(e, "project outline")
	id := fs.String("id", "", "project id")
	if !parse(e, fs, args) || !need(e, map[string]string{"id": *id}) {
		return 1
	}
	dir, err := store.ProjectDir(*id)
	if err != nil {
		return fail(e, "%v", err)
	}
	ref, err := reference.Load(filepath.Join(dir, "reference.json"))
	if err != nil {
		return fail(e, "no reference yet: run `shifu project extract` first (%v)", err)
	}
	out := map[string][]outlineCommit{}
	for name, r := range ref.Repos {
		for k, c := range r.Commits {
			oc := outlineCommit{Commit: k + 1, SHA: c.SHA[:min(7, len(c.SHA))], Subject: c.Subject, Files: []outlineFile{}}
			for _, f := range c.Files {
				of := outlineFile{Path: f.Path, OldPath: f.OldPath, Status: f.Status, Binary: f.Binary, Ambiguous: f.Ambiguous}
				for h, hk := range f.Hunks {
					of.Hunks = append(of.Hunks, outlineHunk{Index: h + 1, OldStart: hk.OldStart, NewStart: hk.NewStart, Preview: preview(hk.Lines)})
				}
				oc.Files = append(oc.Files, of)
			}
			out[name] = append(out[name], oc)
		}
	}
	JSON(e.stdout, map[string]any{"repos": out})
	return 0
}

func preview(lines []gitx.Line) string {
	for _, l := range lines {
		if l.Op != ' ' && strings.TrimSpace(l.Text) != "" {
			s := string(l.Op) + " " + strings.TrimSpace(l.Text)
			if r := []rune(s); len(r) > 80 {
				s = string(r[:80])
			}
			return s
		}
	}
	return ""
}

// repoPaths collects repeatable --repo-path name=path flags.
type repoPaths map[string]string

func (r repoPaths) String() string { return "" }

func (r repoPaths) Set(v string) error {
	name, path, ok := strings.Cut(v, "=")
	if !ok || name == "" || path == "" {
		return fmt.Errorf("want name=path, got %q", v)
	}
	r[name] = path
	return nil
}

func projectCompile(e *env, args []string) int {
	fs := flags(e, "project compile")
	id := fs.String("id", "", "project id")
	paths := repoPaths{}
	fs.Var(paths, "repo-path", "plan mode: name=path of a repo, to check @edit blocks against it (repeatable)")
	if !parse(e, fs, args) || !need(e, map[string]string{"id": *id}) {
		return 1
	}
	p, issues, err := pipeline.Compile(*id, paths)
	return report(e, p, issues, err, "")
}

func report(e *env, p *course.Project, issues []course.Issue, err error, url string) int {
	if err != nil {
		return fail(e, "%v", err)
	}
	if len(issues) > 0 {
		JSON(e.stdout, map[string]any{"ok": false, "issues": issues})
		return 2
	}
	res := map[string]any{"ok": true, "total": p.Total}
	if url != "" {
		res["url"] = url
	}
	JSON(e.stdout, res)
	return 0
}

func projectPublish(e *env, args []string) int {
	fs := flags(e, "project publish")
	id := fs.String("id", "", "project id")
	paths := repoPaths{}
	fs.Var(paths, "repo-path", "plan mode: name=path of a repo, to check @edit blocks against it (repeatable)")
	if !parse(e, fs, args) || !need(e, map[string]string{"id": *id}) {
		return 1
	}
	p, issues, err := pipeline.Publish(*id, now(), paths)
	return report(e, p, issues, err, pipeline.URL(*id))
}

func projectList(e *env, args []string) int {
	fs := flags(e, "project list")
	all := fs.Bool("all", false, "include drafts")
	if !parse(e, fs, args) {
		return 1
	}
	list, err := store.List(*all)
	if err != nil {
		return fail(e, "%v", err)
	}
	JSON(e.stdout, list)
	return 0
}

func projectProgress(e *env, args []string) int {
	fs := flags(e, "project progress")
	id := fs.String("id", "", "project id")
	if !parse(e, fs, args) || !need(e, map[string]string{"id": *id}) {
		return 1
	}
	list, err := store.List(true)
	if err != nil {
		return fail(e, "%v", err)
	}
	for _, s := range list {
		if s.ID != *id {
			continue
		}
		prog, _ := store.LoadProgress(*id)
		JSON(e.stdout, map[string]any{"summary": s, "lastStep": prog.LastStep, "notes": prog.Notes,
			"quizAnswered": len(prog.Quiz), "essaysAnswered": len(prog.Essays)})
		return 0
	}
	return fail(e, "no project %q", *id)
}

func projectQA(e *env, args []string) int {
	fs := flags(e, "project qa")
	id := fs.String("id", "", "project id")
	step := fs.String("step", "", "step id, e.g. m2s3")
	q := fs.String("question", "", "the developer's question")
	file := fs.String("answer-file", "", "Markdown file with the answer")
	if !parse(e, fs, args) || !need(e, map[string]string{"id": *id, "step": *step, "question": *q, "answer-file": *file}) {
		return 1
	}
	answer, err := os.ReadFile(*file)
	if err != nil {
		return fail(e, "%v", err)
	}
	if err := store.AppendQA(*id, store.QA{Step: *step, Q: *q, AHTML: course.Markdown(string(answer))}); err != nil {
		return fail(e, "%v", err)
	}
	JSON(e.stdout, map[string]bool{"ok": true})
	return 0
}

func projectDone(e *env, args []string) int {
	fs := flags(e, "project done")
	id := fs.String("id", "", "project id")
	if !parse(e, fs, args) || !need(e, map[string]string{"id": *id}) {
		return 1
	}
	m, err := store.LoadMeta(*id)
	if err != nil {
		return fail(e, "%v", err)
	}
	m.Status, m.DoneAt = "done", now().UTC().Format(time.RFC3339)
	if err := store.SaveMeta(m); err != nil {
		return fail(e, "%v", err)
	}
	if p, err := store.LoadProject(*id); err == nil {
		p.Status = "done"
		dir, _ := store.ProjectDir(*id)
		if err := fsx.WriteJSON(filepath.Join(dir, "project.json"), p); err != nil {
			return fail(e, "%v", err)
		}
	}
	JSON(e.stdout, map[string]bool{"ok": true})
	return 0
}

type conceptRow struct {
	ID       string `json:"id"`
	Title    string `json:"title"`
	Projects int    `json:"projects"`
}

func conceptsSubs() map[string]sub {
	return map[string]sub{"list": {"concept ids already explained in earlier projects", conceptsList}}
}

func runConcepts(e *env, args []string) int { return dispatch(e, "concepts", conceptsSubs(), args) }

func conceptsList(e *env, _ []string) int {
	reg, err := store.LoadConcepts()
	if err != nil {
		return fail(e, "%v", err)
	}
	rows := []conceptRow{}
	for _, c := range reg {
		seen := map[string]bool{}
		for _, d := range c.Defs {
			seen[d.Project] = true
		}
		for _, u := range c.Uses {
			seen[u.Project] = true
		}
		rows = append(rows, conceptRow{ID: c.ID, Title: c.Title, Projects: len(seen)})
	}
	sort.Slice(rows, func(i, j int) bool { return rows[i].ID < rows[j].ID })
	JSON(e.stdout, rows)
	return 0
}

func projectWelcome(e *env, _ []string) int {
	id, err := welcome.Publish(now())
	if err != nil {
		return fail(e, "%v", err)
	}
	JSON(e.stdout, map[string]string{"id": id, "url": pipeline.URL(id)})
	return 0
}
