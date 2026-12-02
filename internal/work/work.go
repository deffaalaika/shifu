// Package work manages reference clones: isolated copies of the developer's repo under
// <shifu home>/work where Claude builds and verifies a task before writing the course.
// The developer's repo is only read (git clone --local), never changed.
package work

import (
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/deffaalaika/shifu/internal/fsx"
	"github.com/deffaalaika/shifu/internal/gitx"
	"github.com/deffaalaika/shifu/internal/home"
	"github.com/deffaalaika/shifu/internal/store"
)

var nameRe = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9._-]*$`)

// CloneResult describes a fresh reference clone.
type CloneResult struct {
	Path    string   `json:"path"`
	Branch  string   `json:"branch"`
	BaseRef string   `json:"baseRef"`
	BaseSHA string   `json:"baseSha"`
	Copied  []string `json:"copied"`
}

// Clone creates <home>/work/<id>/<name> from devRepo, based on the developer's view of the
// upstream base branch (falling back to their local branch), on a new branch shifu/<id>.
// Files in copy (relative paths the build needs but git does not track) are copied over.
func Clone(id, name, devRepo, base string, copy []string) (CloneResult, error) {
	if !store.ValidID(id) {
		return CloneResult{}, fmt.Errorf("invalid project id %q", id)
	}
	if !nameRe.MatchString(name) {
		return CloneResult{}, fmt.Errorf("invalid repo name %q", name)
	}
	dest, err := home.Path("work", id, name)
	if err != nil {
		return CloneResult{}, err
	}
	if _, err := os.Stat(dest); err == nil {
		return CloneResult{}, fmt.Errorf("%s already exists: remove it with `shifu work remove --id %s` first", dest, id)
	}
	if err := os.MkdirAll(filepath.Dir(dest), 0o700); err != nil {
		return CloneResult{}, err
	}
	dev, err := filepath.Abs(devRepo)
	if err != nil {
		return CloneResult{}, err
	}
	if _, err := gitx.Run(filepath.Dir(dest), "clone", "--quiet", "--local", "--no-checkout", dev, dest); err != nil {
		return CloneResult{}, err
	}
	// The developer's remote-tracking branches show the upstream state they last fetched.
	_, _ = gitx.Run(dest, "fetch", "--quiet", "origin", "+refs/remotes/origin/*:refs/remotes/upstream/*")

	res := CloneResult{Path: dest, Branch: "shifu/" + id, Copied: []string{}}
	for _, ref := range []string{"upstream/" + base, "origin/" + base, base} {
		out, err := gitx.Run(dest, "rev-parse", "--verify", "--quiet", ref+"^{commit}")
		if err == nil {
			res.BaseRef, res.BaseSHA = ref, strings.TrimSpace(out)
			break
		}
	}
	if res.BaseSHA == "" {
		os.RemoveAll(dest)
		return CloneResult{}, fmt.Errorf("base %q not found in %s", base, dev)
	}
	if _, err := gitx.Run(dest, "checkout", "--quiet", "-b", res.Branch, res.BaseSHA); err != nil {
		return CloneResult{}, err
	}
	for _, rel := range copy {
		ok, err := copyUntracked(dev, dest, rel)
		if err != nil {
			return res, err
		}
		if ok {
			res.Copied = append(res.Copied, rel)
		}
	}
	return res, record(id, name, res)
}

func infoPath(id string) (string, error) { return home.Path("projects", id, "work.json") }

// record keeps where each reference clone is and what it is based on, so later sessions
// (ask, verify, resume) do not depend on the conversation that created it.
func record(id, name string, res CloneResult) error {
	info, err := Info(id)
	if err != nil {
		info = map[string]CloneResult{}
	}
	info[name] = res
	p, err := infoPath(id)
	if err != nil {
		return err
	}
	return fsx.WriteJSON(p, info)
}

// Info returns the reference clones recorded for a project, by repo name.
func Info(id string) (map[string]CloneResult, error) {
	if !store.ValidID(id) {
		return nil, fmt.Errorf("invalid project id %q", id)
	}
	p, err := infoPath(id)
	if err != nil {
		return nil, err
	}
	info := map[string]CloneResult{}
	if err := fsx.ReadJSON(p, &info); err != nil {
		return nil, err
	}
	return info, nil
}

func copyUntracked(dev, dest, rel string) (bool, error) {
	clean := filepath.Clean(rel)
	if clean == "." || filepath.IsAbs(clean) || strings.HasPrefix(clean, "..") {
		return false, fmt.Errorf("copy path %q must be relative to the repo", rel)
	}
	src := filepath.Join(dev, clean)
	info, err := os.Stat(src)
	if errors.Is(err, os.ErrNotExist) || (err == nil && info.IsDir()) {
		return false, nil
	} else if err != nil {
		return false, err
	}
	if _, err := gitx.Run(dev, "ls-files", "--error-unmatch", filepath.ToSlash(clean)); err == nil {
		return false, nil // tracked: the clone already has it
	}
	dst := filepath.Join(dest, clean)
	if err := os.MkdirAll(filepath.Dir(dst), 0o700); err != nil {
		return false, err
	}
	in, err := os.Open(src)
	if err != nil {
		return false, err
	}
	defer in.Close()
	out, err := os.OpenFile(dst, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, info.Mode().Perm())
	if err != nil {
		return false, err
	}
	if _, err := io.Copy(out, in); err != nil {
		out.Close()
		return false, err
	}
	return true, out.Close()
}

// Remove deletes every reference clone of a project.
func Remove(id string) error {
	if !store.ValidID(id) {
		return fmt.Errorf("invalid project id %q", id)
	}
	dir, err := home.Path("work", id)
	if err != nil {
		return err
	}
	if p, err := infoPath(id); err == nil {
		os.Remove(p)
	}
	return os.RemoveAll(dir)
}
