// Package reference snapshots verified commits (the "answer key") so a course can show
// their exact code even after the reference clone is deleted.
package reference

import (
	"fmt"
	"regexp"
	"strings"

	"github.com/deffaalaika/shifu/internal/fsx"
	"github.com/deffaalaika/shifu/internal/gitx"
)

// File is one file changed by a commit.
type File struct {
	Path      string      `json:"path"`
	OldPath   string      `json:"oldPath,omitempty"`
	Status    string      `json:"status"` // added, modified, deleted, renamed
	Binary    bool        `json:"binary,omitempty"`
	Lang      string      `json:"lang"`
	Old       string      `json:"old,omitempty"`
	New       string      `json:"new,omitempty"`
	Hunks     []gitx.Hunk `json:"hunks,omitempty"`
	Ambiguous []int       `json:"ambiguous,omitempty"` // hunk indexes whose find text is not unique
}

// Commit is one reference commit.
type Commit struct {
	SHA     string `json:"sha"`
	Subject string `json:"subject"`
	Body    string `json:"body,omitempty"`
	Files   []File `json:"files"`
}

// Repo holds the reference commits of one repository, oldest first.
type Repo struct {
	Base    string   `json:"base"`
	Commits []Commit `json:"commits"`
}

// Reference is the content of a project's reference.json.
type Reference struct {
	Schema int             `json:"schema"`
	Repos  map[string]Repo `json:"repos"`
}

// Load reads a reference.json file.
func Load(path string) (*Reference, error) {
	var r Reference
	if err := fsx.ReadJSON(path, &r); err != nil {
		return nil, err
	}
	if r.Repos == nil {
		r.Repos = map[string]Repo{}
	}
	return &r, nil
}

// Save writes the reference atomically.
func (r *Reference) Save(path string) error {
	if r.Schema == 0 {
		r.Schema = 1
	}
	return fsx.WriteJSON(path, r)
}

var contextSizes = []int{3, 5, 8, 13}

// aiLine matches attribution lines tools add to commit messages. The reference messages
// become the developer's own, so these never reach the course.
var aiLine = regexp.MustCompile(`(?i)^(co-authored-by:.*(claude|anthropic)|claude-session:|https://claude\.ai/code/)|generated with \[?claude code`)

func stripAIAttribution(body string) string {
	var kept []string
	for _, l := range strings.Split(body, "\n") {
		if aiLine.MatchString(strings.TrimSpace(l)) {
			continue
		}
		kept = append(kept, l)
	}
	out := strings.Join(kept, "\n")
	for strings.Contains(out, "\n\n\n") {
		out = strings.ReplaceAll(out, "\n\n\n", "\n\n")
	}
	return strings.TrimSpace(out)
}

// Extract snapshots the first-parent commits in base..head of the repository at dir.
func Extract(dir, base, head string) (Repo, error) {
	baseSHA, err := revParse(dir, base)
	if err != nil {
		return Repo{}, err
	}
	headSHA, err := revParse(dir, head)
	if err != nil {
		return Repo{}, err
	}
	out, err := gitx.Run(dir, "rev-list", "--reverse", "--first-parent", baseSHA+".."+headSHA)
	if err != nil {
		return Repo{}, err
	}
	repo := Repo{Base: baseSHA, Commits: []Commit{}}
	for _, sha := range strings.Fields(out) {
		c, err := extractCommit(dir, sha)
		if err != nil {
			return Repo{}, err
		}
		repo.Commits = append(repo.Commits, c)
	}
	return repo, nil
}

func revParse(dir, rev string) (string, error) {
	out, err := gitx.Run(dir, "rev-parse", "--verify", rev+"^{commit}")
	return strings.TrimSpace(out), err
}

func extractCommit(dir, sha string) (Commit, error) {
	parents, err := gitx.Run(dir, "rev-list", "--parents", "-n", "1", sha)
	if err != nil {
		return Commit{}, err
	}
	f := strings.Fields(parents)
	if len(f) > 2 {
		return Commit{}, fmt.Errorf("merge commit %s is not supported: rebuild the reference as a linear history", sha[:7])
	}
	if len(f) < 2 {
		return Commit{}, fmt.Errorf("commit %s has no parent", sha[:7])
	}
	parent := f[1]

	msg, err := gitx.Run(dir, "log", "-1", "--format=%s%x00%b", sha)
	if err != nil {
		return Commit{}, err
	}
	subject, body, _ := strings.Cut(msg, "\x00")
	c := Commit{SHA: sha, Subject: strings.TrimSpace(subject), Body: stripAIAttribution(body), Files: []File{}}

	changes, err := gitx.Changes(dir, parent, sha)
	if err != nil {
		return Commit{}, err
	}
	for _, ch := range changes {
		file, err := extractFile(dir, parent, sha, ch)
		if err != nil {
			return Commit{}, err
		}
		c.Files = append(c.Files, file)
	}
	return c, nil
}

func extractFile(dir, parent, sha string, ch gitx.Change) (File, error) {
	f := File{Path: ch.Path, OldPath: ch.OldPath, Binary: ch.Binary, Lang: LangFor(ch.Path)}
	switch ch.Status {
	case 'A':
		f.Status = "added"
	case 'D':
		f.Status = "deleted"
	case 'R':
		f.Status = "renamed"
	default:
		f.Status = "modified"
	}
	if f.Binary {
		return f, nil
	}
	var err error
	oldPath := ch.Path
	if ch.OldPath != "" {
		oldPath = ch.OldPath
	}
	if f.Status != "added" {
		if f.Old, err = blob(dir, parent, oldPath); err != nil {
			return f, err
		}
	}
	if f.Status != "deleted" {
		if f.New, err = blob(dir, sha, ch.Path); err != nil {
			return f, err
		}
	}
	if f.Status == "modified" || f.Status == "renamed" {
		f.Hunks, f.Ambiguous, err = widenedHunks(dir, parent, sha, oldPath, ch.Path, f.Old)
		if err != nil {
			return f, err
		}
	}
	return f, nil
}

func blob(dir, rev, path string) (string, error) {
	return gitx.Run(dir, "cat-file", "blob", rev+":"+path)
}

// widenedHunks diffs one file with growing context until every hunk's find text
// (context + removed lines) occurs exactly once in the old file.
func widenedHunks(dir, parent, sha, oldPath, newPath, old string) ([]gitx.Hunk, []int, error) {
	oldLines := splitLines(old)
	var hunks []gitx.Hunk
	var ambiguous []int
	for _, n := range contextSizes {
		args := []string{"diff", "--no-color", "--no-ext-diff", "-M", fmt.Sprintf("-U%d", n), parent, sha, "--"}
		if oldPath != newPath {
			args = append(args, oldPath, newPath)
		} else {
			args = append(args, newPath)
		}
		out, err := gitx.Run(dir, args...)
		if err != nil {
			return nil, nil, err
		}
		if hunks, err = gitx.ParseHunks(out); err != nil {
			return nil, nil, err
		}
		ambiguous = nil
		for i, h := range hunks {
			if occurrences(oldLines, findLines(h)) > 1 {
				ambiguous = append(ambiguous, i)
			}
		}
		if len(ambiguous) == 0 {
			return hunks, nil, nil
		}
	}
	return hunks, ambiguous, nil
}

func findLines(h gitx.Hunk) []string {
	var out []string
	for _, l := range h.Lines {
		if l.Op != '+' {
			out = append(out, l.Text)
		}
	}
	return out
}

// occurrences counts the line positions where block matches, overlaps included.
func occurrences(lines, block []string) int {
	if len(block) == 0 {
		return 1
	}
	n := 0
	for i := 0; i+len(block) <= len(lines); i++ {
		match := true
		for j := range block {
			if lines[i+j] != block[j] {
				match = false
				break
			}
		}
		if match {
			n++
		}
	}
	return n
}

func splitLines(s string) []string {
	if s == "" {
		return nil
	}
	return strings.Split(strings.TrimSuffix(s, "\n"), "\n")
}
