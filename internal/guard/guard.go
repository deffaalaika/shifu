// Package guard is the PreToolUse hook that keeps Claude out of the developer's repos while
// /shifu runs: no edits and no state-changing git there, and no pushes anywhere. Work under
// the shifu home (reference clones, course files) is allowed. It is a safety net for a
// well-meaning Claude, not a sandbox.
package guard

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

const maxDepth = 5

var writeTools = map[string]bool{"Edit": true, "Write": true, "MultiEdit": true, "NotebookEdit": true}

type hookPayload struct {
	ToolName  string `json:"tool_name"`
	ToolInput struct {
		FilePath     string `json:"file_path"`
		NotebookPath string `json:"notebook_path"`
		Command      string `json:"command"`
	} `json:"tool_input"`
	Cwd string `json:"cwd"`
}

type checker struct {
	home string // shifu home, symlinks resolved
}

// Check returns why the tool call must be blocked, or "" to allow it. A malformed payload
// is allowed, so a broken hook never locks the session.
func Check(raw []byte, shifuHome string) string {
	var p hookPayload
	if err := json.Unmarshal(raw, &p); err != nil {
		return ""
	}
	cwd := p.Cwd
	if cwd == "" {
		cwd, _ = os.Getwd()
	}
	c := &checker{home: resolve(shifuHome, "/")}
	cwd = resolve(cwd, "/")
	switch {
	case writeTools[p.ToolName]:
		target := p.ToolInput.FilePath
		if target == "" {
			target = p.ToolInput.NotebookPath
		}
		if target == "" {
			return ""
		}
		resolved := resolve(target, cwd)
		if r := c.planBlocked(resolved); r != "" {
			return r
		}
		if root := c.protected(resolved); root != "" {
			return msgWrite(root)
		}
	case p.ToolName == "Bash":
		return c.bash(p.ToolInput.Command, cwd, 0)
	}
	return ""
}

func msgWrite(root string) string {
	return fmt.Sprintf("shifu: Claude does not edit the developer's repo (%s). Build in the reference clone under ~/.shifu/work, and put the change in the course for the developer.", root)
}

func (c *checker) bash(cmd, cwd string, depth int) string {
	for _, seg := range splitCommands(stripHeredocs(cmd)) {
		t, quoted := tokensQ(seg)
		if len(t) == 0 {
			continue
		}
		if script, ok := innerScript(t); ok {
			if depth < maxDepth {
				if r := c.bash(script, cwd, depth+1); r != "" {
					return r
				}
			}
			continue
		}
		if id := c.cloneForPlan(t, cwd); id != "" {
			return fmt.Sprintf("shifu: %s is in plan mode: no reference clone. Read the repo and write the course with @file or @edit.", id)
		}
		if cmd := stripWrappers(t); len(cmd) > 0 && (cmd[0] == "cd" || cmd[0] == "pushd") {
			dir := "~"
			if len(cmd) > 1 {
				dir = cmd[1]
			}
			cwd = resolve(dir, cwd)
			continue
		}
		// Redirects first: they write files whatever the command (git show > file included).
		for _, w := range writeTargets(t, quoted) {
			resolved := resolve(w, cwd)
			if r := c.planBlocked(resolved); r != "" {
				return r
			}
			if root := c.protected(resolved); root != "" {
				return msgWrite(root)
			}
		}
		if sub, dir, ok := gitCall(t); ok {
			if sub[0] == "push" {
				return "shifu: Claude never pushes. Pushing is the developer's step in the course."
			}
			target := cwd
			if dir != "" {
				target = resolve(dir, cwd)
			}
			if changesState(sub) {
				if root := c.protected(target); root != "" {
					return fmt.Sprintf("shifu: `git %s` changes the developer's repo (%s). The developer runs it; put the command in the course.", strings.Join(first(sub, 3), " "), root)
				}
			}
			continue
		}
		if task := gradleWrite(t); task != "" {
			if root := c.protected(cwd); root != "" {
				return fmt.Sprintf("shifu: Gradle %s rewrites sources in the developer's repo (%s). Use the check variant instead (ktlintCheck, detekt without auto-correct).", task, root)
			}
		}
		if pm := packageChange(stripWrappers(t)); pm != "" {
			if root := c.protected(cwd); root != "" {
				return fmt.Sprintf("shifu: `%s` can rewrite package.json or the lockfile in the developer's repo (%s). Install with `npm ci` or `--frozen-lockfile`, or put the dependency change in the course.", pm, root)
			}
		}
		if tool := rewriter(t); tool != "" {
			if root := c.protected(cwd); root != "" {
				return fmt.Sprintf("shifu: %s rewrites files in the developer's repo (%s). Use its check mode, or put the change in the course.", tool, root)
			}
		}
	}
	return ""
}

func first(s []string, n int) []string {
	if len(s) > n {
		return s[:n]
	}
	return s
}

// planBlocked explains why writing at path is refused because it lies in the reference
// clone of a plan-mode project or of a repo the profile puts in plan mode (plan mode: Claude
// writes no code, not even in a clone).
func (c *checker) planBlocked(path string) string {
	work := filepath.Join(c.home, "work") + string(filepath.Separator)
	if !strings.HasPrefix(path, work) {
		return ""
	}
	parts := strings.SplitN(strings.TrimPrefix(path, work), string(filepath.Separator), 3)
	id, repo := parts[0], ""
	if len(parts) > 1 {
		repo = parts[1]
	}
	if c.mode(id) == "plan" || (repo != "" && c.profileMode(repo, "") == "plan") {
		return fmt.Sprintf("shifu: %s is in plan mode: Claude writes no code, not even in a clone. Put the change in the course with @file or @edit.", id)
	}
	return ""
}

// profileMode is the mode the developer's profile gives the repo named name or living at
// path ("" when the profile does not say).
func (c *checker) profileMode(name, path string) string {
	var a struct {
		Repos []struct {
			Name string `json:"name"`
			Path string `json:"path"`
			Mode string `json:"mode"`
		} `json:"repos"`
	}
	b, err := os.ReadFile(filepath.Join(c.home, "profile", "answers.json"))
	if err != nil || json.Unmarshal(b, &a) != nil {
		return ""
	}
	for _, r := range a.Repos {
		if (name != "" && r.Name == name) || (path != "" && r.Path != "" && resolve(r.Path, "/") == path) {
			return r.Mode
		}
	}
	return ""
}

// mode reads a project's mode from its meta.json ("" when unknown).
func (c *checker) mode(id string) string {
	var m struct {
		Mode string `json:"mode"`
	}
	b, err := os.ReadFile(filepath.Join(c.home, "projects", id, "meta.json"))
	if err != nil || json.Unmarshal(b, &m) != nil {
		return ""
	}
	return m.Mode
}

// cloneForPlan names what is in plan mode when the segment runs `shifu work clone` for a
// plan-mode project, or for a repo (by name or path) the profile puts in plan mode.
func (c *checker) cloneForPlan(t []string, cwd string) string {
	cmd := stripWrappers(t)
	if len(cmd) < 3 || filepath.Base(cmd[0]) != "shifu" || cmd[1] != "work" || cmd[2] != "clone" {
		return ""
	}
	val := func(flag string) string {
		for i := 3; i < len(cmd); i++ {
			if v, ok := strings.CutPrefix(cmd[i], flag+"="); ok {
				return v
			}
			if (cmd[i] == flag || cmd[i] == "-"+strings.TrimPrefix(flag, "--")) && i+1 < len(cmd) {
				return cmd[i+1]
			}
		}
		return ""
	}
	if id := val("--id"); id != "" && c.mode(id) == "plan" {
		return "project " + id
	}
	if repo := val("--repo"); repo != "" && c.profileMode(repo, "") == "plan" {
		return "repo " + repo
	}
	if path := val("--path"); path != "" && c.profileMode("", resolve(path, cwd)) == "plan" {
		return "repo " + path
	}
	return ""
}

// protected returns the git work tree that path lies in when it is a developer repo, i.e.
// not inside the shifu home. "" means writing there is fine.
func (c *checker) protected(path string) string {
	if inside(path, c.home) {
		return ""
	}
	root := gitRoot(path)
	if root == "" || inside(root, c.home) {
		return ""
	}
	return root
}

func inside(p, root string) bool {
	return p == root || strings.HasPrefix(p, root+string(filepath.Separator))
}

func gitRoot(p string) string {
	for d := p; ; {
		if _, err := os.Lstat(filepath.Join(d, ".git")); err == nil {
			return d
		}
		parent := filepath.Dir(d)
		if parent == d {
			return ""
		}
		d = parent
	}
}

// resolve makes raw absolute (relative to cwd, ~ expanded) and resolves symlinks of its
// nearest existing ancestor, so /tmp and /private/tmp compare equal.
func resolve(raw, cwd string) string {
	p := os.Expand(raw, func(name string) string {
		if name == "PWD" {
			return cwd
		}
		if name == "HOME" {
			if h, err := os.UserHomeDir(); err == nil {
				return h
			}
		}
		return os.Getenv(name)
	})
	if p == "~" || strings.HasPrefix(p, "~/") {
		if h, err := os.UserHomeDir(); err == nil {
			p = h + p[1:]
		}
	}
	if !filepath.IsAbs(p) {
		p = filepath.Join(cwd, p)
	}
	p = filepath.Clean(p)
	rest := ""
	for q := p; ; {
		if r, err := filepath.EvalSymlinks(q); err == nil {
			return filepath.Join(r, rest)
		}
		parent := filepath.Dir(q)
		if parent == q {
			return p
		}
		rest = filepath.Join(filepath.Base(q), rest)
		q = parent
	}
}
