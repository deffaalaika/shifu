// Package profile holds the developer's birth answers (answers.json): the single source of
// truth the personal skill is rendered from.
package profile

import (
	"fmt"
	"path/filepath"
	"regexp"
	"slices"

	"github.com/deffaalaika/shifu/internal/fsx"
)

// Answers is ~/.shifu/profile/answers.json, schema 1.
type Answers struct {
	Schema  int     `json:"schema"`
	You     You     `json:"you"`
	Rules   Rules   `json:"rules"`
	Git     Git     `json:"git"`
	Repos   []Repo  `json:"repos"`
	Website Website `json:"website"`
}

// You describes the developer.
type You struct {
	Name     string   `json:"name"`
	Roles    []string `json:"roles"`
	Level    string   `json:"level"`
	Stack    []string `json:"stack"`
	Language string   `json:"language"`
	Tone     string   `json:"tone"`
	Depth    string   `json:"depth"`
	Growth   []string `json:"growth"`
}

// Rules are the developer's and their company's constraints.
type Rules struct {
	AIWritesCode string   `json:"aiWritesCode"` // yes or no: may Claude write code in a clone?
	ShareScreens bool     `json:"shareScreens"`
	Device       Device   `json:"device"`
	Never        []string `json:"never"`
}

// Device holds device and emulator preferences.
type Device struct {
	Prefer   string `json:"prefer"`   // physical, emulator, none
	Emulator string `json:"emulator"` // headless, window
	AVD      string `json:"avd"`
}

// Git holds branch, commit, push and PR habits.
type Git struct {
	Branch     string   `json:"branch"`
	Convention string   `json:"convention"` // repo, conventional, ticket, custom
	Template   string   `json:"template"`
	Ticket     string   `json:"ticket"`
	Push       string   `json:"push"` // each-commit, end, first-and-end
	PR         PR       `json:"pr"`
	Merge      string   `json:"merge"`
	Reviewers  []string `json:"reviewers"`
}

// PR holds pull-request habits.
type PR struct {
	DraftEarly bool   `json:"draftEarly"`
	Template   string `json:"template"`
}

// Repo is one repository the developer works in.
type Repo struct {
	Name      string   `json:"name"`
	Path      string   `json:"path"`
	Playbook  string   `json:"playbook"`
	Base      string   `json:"base"`
	Mode      string   `json:"mode"` // build or plan
	Copy      []string `json:"copy"`
	Commands  Commands `json:"commands"`
	DependsOn []string `json:"dependsOn"`
}

// Commands are the repo's own build, test, lint and run commands.
type Commands struct {
	Build string `json:"build"`
	Test  string `json:"test"`
	Lint  string `json:"lint"`
	Run   string `json:"run"`
}

// Website holds the local website settings.
type Website struct {
	Port        int  `json:"port"`
	Autostart   bool `json:"autostart"`
	OpenBrowser bool `json:"openBrowser"`
}

// Load reads answers.json.
func Load(path string) (*Answers, error) {
	var a Answers
	if err := fsx.ReadJSON(path, &a); err != nil {
		return nil, err
	}
	return &a, nil
}

// Save writes answers.json atomically.
func (a *Answers) Save(path string) error {
	a.Schema = 1
	return fsx.WriteJSON(path, a)
}

// Port is the website port (4747 when unset).
func (a *Answers) Port() int {
	if a.Website.Port == 0 {
		return 4747
	}
	return a.Website.Port
}

var playbookOrder = []string{"android", "ios", "web", "backend", "generic"}

// Playbooks lists the playbooks the personal skill needs: from roles and repos, plus generic.
func (a *Answers) Playbooks() []string {
	need := map[string]bool{"generic": true}
	for _, r := range a.You.Roles {
		if slices.Contains(playbookOrder, r) {
			need[r] = true
		}
	}
	for _, r := range a.Repos {
		need[r.Playbook] = true
	}
	var out []string
	for _, p := range playbookOrder {
		if need[p] {
			out = append(out, p)
		}
	}
	return out
}

var repoNameRe = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9._-]*$`)

func oneOf(probs *[]string, field, v string, allowed ...string) {
	if !slices.Contains(allowed, v) {
		*probs = append(*probs, fmt.Sprintf("%s must be one of %v, got %q", field, allowed, v))
	}
}

// Validate lists every problem; an empty list means the answers can be rendered.
func (a *Answers) Validate() []string {
	var p []string
	if a.Schema != 1 {
		p = append(p, fmt.Sprintf("schema must be 1, got %d", a.Schema))
	}
	if a.You.Name == "" {
		p = append(p, "you.name is required")
	}
	if a.You.Language == "" {
		p = append(p, "you.language is required (for example en or id)")
	}
	for i, r := range a.You.Roles {
		oneOf(&p, fmt.Sprintf("you.roles[%d]", i), r, "android", "ios", "web", "backend", "data", "other")
	}
	oneOf(&p, "you.level", a.You.Level, "junior", "mid", "senior", "lead")
	oneOf(&p, "you.tone", a.You.Tone, "casual", "neutral", "formal")
	oneOf(&p, "you.depth", a.You.Depth, "from-zero", "adaptive", "concise")
	oneOf(&p, "rules.aiWritesCode", a.Rules.AIWritesCode, "yes", "no")
	oneOf(&p, "rules.device.prefer", a.Rules.Device.Prefer, "physical", "emulator", "none", "")
	oneOf(&p, "rules.device.emulator", a.Rules.Device.Emulator, "headless", "window", "")
	oneOf(&p, "git.convention", a.Git.Convention, "repo", "conventional", "ticket", "custom")
	if a.Git.Convention == "custom" && a.Git.Template == "" {
		p = append(p, "git.template is required when git.convention is custom")
	}
	oneOf(&p, "git.push", a.Git.Push, "each-commit", "end", "first-and-end")
	oneOf(&p, "git.merge", a.Git.Merge, "squash", "merge", "rebase", "unknown", "")
	seen := map[string]bool{}
	for i, r := range a.Repos {
		f := fmt.Sprintf("repos[%d]", i)
		if !repoNameRe.MatchString(r.Name) {
			p = append(p, fmt.Sprintf("%s.name %q must be letters, digits, dot, dash or underscore", f, r.Name))
		}
		if seen[r.Name] {
			p = append(p, fmt.Sprintf("%s.name %q is used twice", f, r.Name))
		}
		seen[r.Name] = true
		if !filepath.IsAbs(r.Path) {
			p = append(p, fmt.Sprintf("%s.path must be absolute, got %q", f, r.Path))
		}
		oneOf(&p, f+".playbook", r.Playbook, "android", "ios", "web", "backend", "generic")
		oneOf(&p, f+".mode", r.Mode, "build", "plan")
		if r.Base == "" {
			p = append(p, f+".base is required (the branch work starts from)")
		}
	}
	if a.Website.Port < 0 || a.Website.Port > 65535 {
		p = append(p, "website.port must be 1-65535")
	}
	return p
}
