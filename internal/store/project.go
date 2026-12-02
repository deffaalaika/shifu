// Package store reads and writes shifu's data directory: projects, progress, the concept
// registry, the search index and the server info file.
package store

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"time"

	"github.com/deffaalaika/shifu/internal/course"
	"github.com/deffaalaika/shifu/internal/fsx"
	"github.com/deffaalaika/shifu/internal/home"
)

var idRe = regexp.MustCompile(`^[a-z0-9][a-z0-9-]*$`)

// ValidID reports whether id is a safe project id.
func ValidID(id string) bool { return idRe.MatchString(id) && len(id) <= 80 }

// ProjectsDir returns <home>/projects.
func ProjectsDir() (string, error) { return home.Path("projects") }

// ProjectDir returns the folder of project id, rejecting unsafe ids.
func ProjectDir(id string) (string, error) {
	if !ValidID(id) {
		return "", fmt.Errorf("invalid project id %q", id)
	}
	return home.Path("projects", id)
}

// Meta is a project's meta.json.
type Meta struct {
	ID          string             `json:"id"`
	Title       string             `json:"title"`
	Mode        string             `json:"mode"`
	Status      string             `json:"status"` // draft, active, done
	CreatedAt   string             `json:"createdAt"`
	PublishedAt string             `json:"publishedAt,omitempty"`
	DoneAt      string             `json:"doneAt,omitempty"`
	Repos       []course.RepoFront `json:"repos,omitempty"`
}

// Slugify turns a title into a short URL-safe slug.
func Slugify(title string) string {
	var b strings.Builder
	dash := false
	for _, r := range strings.ToLower(title) {
		if (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') {
			b.WriteRune(r)
			dash = false
		} else if !dash && b.Len() > 0 {
			b.WriteByte('-')
			dash = true
		}
	}
	s := strings.Trim(b.String(), "-")
	if len(s) > 40 {
		s = strings.TrimRight(s[:40], "-")
	}
	if s == "" {
		return "project"
	}
	return s
}

// NewProject creates a draft project folder and returns its id and path.
func NewProject(title, mode string, now time.Time) (string, string, error) {
	base := now.Format("2006-01-02") + "-" + Slugify(title)
	for n := 1; ; n++ {
		id := base
		if n > 1 {
			id = fmt.Sprintf("%s-%d", base, n)
		}
		dir, err := ProjectDir(id)
		if err != nil {
			return "", "", err
		}
		if err := os.MkdirAll(filepath.Dir(dir), 0o700); err != nil {
			return "", "", err
		}
		if err := os.Mkdir(dir, 0o700); errors.Is(err, os.ErrExist) {
			continue
		} else if err != nil {
			return "", "", err
		}
		if err := os.MkdirAll(filepath.Join(dir, "assets"), 0o700); err != nil {
			return "", "", err
		}
		m := Meta{ID: id, Title: title, Mode: mode, Status: "draft", CreatedAt: now.UTC().Format(time.RFC3339)}
		if err := SaveMeta(m); err != nil {
			return "", "", err
		}
		return id, dir, nil
	}
}

// LoadMeta reads a project's meta.json.
func LoadMeta(id string) (Meta, error) {
	var m Meta
	dir, err := ProjectDir(id)
	if err != nil {
		return m, err
	}
	err = fsx.ReadJSON(filepath.Join(dir, "meta.json"), &m)
	return m, err
}

// SaveMeta writes a project's meta.json.
func SaveMeta(m Meta) error {
	dir, err := ProjectDir(m.ID)
	if err != nil {
		return err
	}
	return fsx.WriteJSON(filepath.Join(dir, "meta.json"), m)
}

// LoadProject reads a project's compiled project.json.
func LoadProject(id string) (*course.Project, error) {
	dir, err := ProjectDir(id)
	if err != nil {
		return nil, err
	}
	var p course.Project
	if err := fsx.ReadJSON(filepath.Join(dir, "project.json"), &p); err != nil {
		return nil, err
	}
	return &p, nil
}

// StepRef points at a step.
type StepRef struct {
	ID    string `json:"id"`
	Title string `json:"title"`
}

// Summary is one row of the project list.
type Summary struct {
	ID        string   `json:"id"`
	Title     string   `json:"title"`
	Status    string   `json:"status"`
	Mode      string   `json:"mode"`
	Repo      string   `json:"repo"`
	CreatedAt string   `json:"createdAt"`
	UpdatedAt string   `json:"updatedAt"`
	Done      int      `json:"done"`
	Total     int      `json:"total"`
	Current   *StepRef `json:"current,omitempty"`
}

var statusRank = map[string]int{"active": 0, "draft": 1, "done": 2}

// List summarizes projects: active first, then done, newest first. Drafts (not yet
// published) are included only when includeDrafts is true.
func List(includeDrafts bool) ([]Summary, error) {
	root, err := ProjectsDir()
	if err != nil {
		return nil, err
	}
	entries, err := os.ReadDir(root)
	if errors.Is(err, os.ErrNotExist) {
		return []Summary{}, nil
	} else if err != nil {
		return nil, err
	}
	out := []Summary{}
	for _, e := range entries {
		if !e.IsDir() || !ValidID(e.Name()) {
			continue
		}
		m, err := LoadMeta(e.Name())
		if err != nil || (m.Status == "draft" && !includeDrafts) {
			continue
		}
		out = append(out, summarize(m))
	}
	sort.SliceStable(out, func(i, j int) bool {
		a, b := out[i], out[j]
		if statusRank[a.Status] != statusRank[b.Status] {
			return statusRank[a.Status] < statusRank[b.Status]
		}
		if a.CreatedAt != b.CreatedAt {
			return a.CreatedAt > b.CreatedAt
		}
		return a.ID > b.ID
	})
	return out, nil
}

func summarize(m Meta) Summary {
	s := Summary{ID: m.ID, Title: m.Title, Status: m.Status, Mode: m.Mode, CreatedAt: m.CreatedAt, UpdatedAt: m.PublishedAt}
	if s.UpdatedAt == "" {
		s.UpdatedAt = m.CreatedAt
	}
	if len(m.Repos) > 0 {
		s.Repo = m.Repos[0].Name
	}
	p, err := LoadProject(m.ID)
	if err != nil {
		return s
	}
	prog, _ := LoadProgress(m.ID)
	if prog.UpdatedAt != "" {
		s.UpdatedAt = prog.UpdatedAt
	}
	for _, mod := range p.Modules {
		for _, st := range mod.Steps {
			s.Total++
			if prog.Steps[st.ID].Done {
				s.Done++
			} else if s.Current == nil {
				s.Current = &StepRef{ID: st.ID, Title: st.Title}
			}
		}
	}
	return s
}

// Published returns the compiled projects that are active or done, oldest id first.
func Published() ([]*course.Project, error) {
	list, err := List(false)
	if err != nil {
		return nil, err
	}
	sort.Slice(list, func(i, j int) bool { return list[i].ID < list[j].ID })
	var out []*course.Project
	for _, s := range list {
		if p, err := LoadProject(s.ID); err == nil {
			out = append(out, p)
		}
	}
	return out, nil
}
