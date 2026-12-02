// Package skill renders the personal /shifu skill from the base skill's templates and the
// developer's answers. Rendering is deterministic: re-running it after a base update gives
// the new workflow with the same personalization, and never touches custom.md.
package skill

import (
	"bytes"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"text/template"
	"time"

	"github.com/deffaalaika/shifu/internal/fsx"
	"github.com/deffaalaika/shifu/internal/profile"
)

// Options configures one render.
type Options struct {
	Answers  *profile.Answers
	SkillDir string // root of the installed base skill (templates/, references/)
	OutDir   string // the personal skill folder, e.g. ~/.claude/skills/shifu
	Bin      string // absolute path of the shifu binary
	Home     string // shifu data folder
	Version  string
	Now      time.Time
}

// Result reports what was written.
type Result struct {
	OutDir    string   `json:"outDir"`
	Files     []string `json:"files"`
	Playbooks []string `json:"playbooks"`
	Backup    string   `json:"backup,omitempty"`
}

// RepoData is a repo as templates see it.
type RepoData struct {
	profile.Repo
	NotesFile string // relative to the skill folder, "" when there are no notes
}

type data struct {
	A          *profile.Answers
	Bin        string
	Home       string
	Version    string
	Port       int
	Playbooks  []string
	Repos      []RepoData
	RenderedAt string
}

const defaultCustom = `# Your own rules

Anything you write in this file is yours: shifu reads it on every run and never overwrites it,
even when the skill is regenerated after an update. Use it for rules that are not in the
interview yet.
`

const defaultLessons = `# Lessons

Nothing yet. After each project, shifu proposes lessons here (with your approval).
`

var funcs = template.FuncMap{
	"sq":    func(s string) string { return strings.ReplaceAll(s, "'", "''") },
	"join":  strings.Join,
	"lower": strings.ToLower,
	"upper": strings.ToUpper,
}

// Render writes the personal skill into a temporary folder and swaps it into place,
// keeping the previous version in <home>/backups (last three).
func Render(o Options) (Result, error) {
	if probs := o.Answers.Validate(); len(probs) > 0 {
		return Result{}, fmt.Errorf("answers.json has problems:\n- %s", strings.Join(probs, "\n- "))
	}
	if o.Now.IsZero() {
		o.Now = time.Now()
	}
	stamp := o.Now.UTC().Format("20060102-150405")
	// Build outside the skills folder: an interrupted render must not leave a second
	// complete "shifu" skill there. Older versions did; remove what they left.
	if old, _ := filepath.Glob(o.OutDir + ".tmp-*"); len(old) > 0 {
		for _, p := range old {
			os.RemoveAll(p)
		}
	}
	tmp := filepath.Join(o.Home, "tmp", "skill-render-"+stamp)
	os.RemoveAll(tmp)
	if err := os.MkdirAll(tmp, 0o755); err != nil {
		return Result{}, err
	}
	res := Result{OutDir: o.OutDir, Playbooks: o.Answers.Playbooks()}
	ok := false
	defer func() {
		if !ok {
			os.RemoveAll(tmp)
		}
	}()

	d := data{A: o.Answers, Bin: o.Bin, Home: o.Home, Version: o.Version, Port: o.Answers.Port(),
		Playbooks: res.Playbooks, RenderedAt: o.Now.UTC().Format(time.RFC3339)}
	notesDir := filepath.Join(o.Home, "profile", "repos")
	for _, r := range o.Answers.Repos {
		rd := RepoData{Repo: r}
		if _, err := os.Stat(filepath.Join(notesDir, r.Name+".md")); err == nil {
			rd.NotesFile = "repos/" + r.Name + ".md"
		}
		d.Repos = append(d.Repos, rd)
	}

	write := func(rel string, content []byte) error {
		res.Files = append(res.Files, rel)
		return fsx.WriteFileAtomic(filepath.Join(tmp, rel), content, 0o644)
	}

	tdir := filepath.Join(o.SkillDir, "templates")
	err := filepath.WalkDir(tdir, func(p string, e fs.DirEntry, err error) error {
		if err != nil || e.IsDir() {
			return err
		}
		rel, _ := filepath.Rel(tdir, p)
		src, err := os.ReadFile(p)
		if err != nil {
			return err
		}
		if !strings.HasSuffix(rel, ".tmpl") {
			return write(rel, src)
		}
		t, err := template.New(rel).Funcs(funcs).Option("missingkey=error").Parse(string(src))
		if err != nil {
			return fmt.Errorf("template %s: %w", rel, err)
		}
		var buf bytes.Buffer
		if err := t.Execute(&buf, d); err != nil {
			return fmt.Errorf("template %s: %w", rel, err)
		}
		return write(strings.TrimSuffix(rel, ".tmpl"), buf.Bytes())
	})
	if err != nil {
		return Result{}, err
	}

	copyIn := func(src, rel string, fallback string) error {
		b, err := os.ReadFile(src)
		if errors.Is(err, os.ErrNotExist) && fallback != "" {
			b, err = []byte(fallback), nil
		}
		if errors.Is(err, os.ErrNotExist) {
			return nil
		}
		if err != nil {
			return err
		}
		return write(rel, b)
	}
	if err := copyIn(filepath.Join(o.SkillDir, "references", "course-format.md"), "references/course-format.md", ""); err != nil {
		return Result{}, err
	}
	for _, pb := range res.Playbooks {
		if err := copyIn(filepath.Join(o.SkillDir, "references", "playbooks", pb+".md"), "references/playbooks/"+pb+".md", ""); err != nil {
			return Result{}, err
		}
	}
	if notes, err := os.ReadDir(notesDir); err == nil {
		for _, n := range notes {
			if !n.IsDir() && strings.HasSuffix(n.Name(), ".md") {
				if err := copyIn(filepath.Join(notesDir, n.Name()), "references/repos/"+n.Name(), ""); err != nil {
					return Result{}, err
				}
			}
		}
	}
	if err := copyIn(filepath.Join(o.Home, "profile", "lessons.md"), "references/lessons.md", defaultLessons); err != nil {
		return Result{}, err
	}
	if err := copyIn(filepath.Join(o.OutDir, "custom.md"), "custom.md", defaultCustom); err != nil {
		return Result{}, err
	}
	meta := fmt.Sprintf("{\n  \"baseVersion\": %q,\n  \"renderedAt\": %q\n}\n", o.Version, d.RenderedAt)
	if err := write(".shifu.json", []byte(meta)); err != nil {
		return Result{}, err
	}

	if _, err := os.Stat(o.OutDir); err == nil {
		backups := filepath.Join(o.Home, "backups")
		if err := os.MkdirAll(backups, 0o700); err != nil {
			return Result{}, err
		}
		res.Backup = filepath.Join(backups, "skill-"+stamp)
		os.RemoveAll(res.Backup)
		if err := os.Rename(o.OutDir, res.Backup); err != nil {
			return Result{}, err
		}
		pruneBackups(backups, 3)
	} else if err := os.MkdirAll(filepath.Dir(o.OutDir), 0o755); err != nil {
		return Result{}, err
	}
	if err := os.Rename(tmp, o.OutDir); err != nil {
		return Result{}, err
	}
	ok = true
	sort.Strings(res.Files)
	return res, nil
}

func pruneBackups(dir string, keep int) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return
	}
	var names []string
	for _, e := range entries {
		if e.IsDir() && strings.HasPrefix(e.Name(), "skill-") {
			names = append(names, e.Name())
		}
	}
	sort.Strings(names)
	for len(names) > keep {
		os.RemoveAll(filepath.Join(dir, names[0]))
		names = names[1:]
	}
}
