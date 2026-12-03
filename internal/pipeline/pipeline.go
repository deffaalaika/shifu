// Package pipeline compiles and publishes projects: course.md + reference.json in,
// project.json and refreshed registries out.
package pipeline

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/deffaalaika/shifu/internal/assets"
	"github.com/deffaalaika/shifu/internal/course"
	"github.com/deffaalaika/shifu/internal/fsx"
	"github.com/deffaalaika/shifu/internal/gitx"
	"github.com/deffaalaika/shifu/internal/reference"
	"github.com/deffaalaika/shifu/internal/store"
)

// MaxScreenWidth is the width screenshots are reduced to for the website.
const MaxScreenWidth = 1280

// Compile parses, validates and compiles a project's course.md. When there are issues,
// project.json is left untouched and the issues are returned. repoPaths (repo name ->
// path of the developer's repo) lets plan mode check @edit blocks against the real files.
func Compile(id string, repoPaths map[string]string) (*course.Project, []course.Issue, error) {
	meta, err := store.LoadMeta(id)
	if err != nil {
		return nil, nil, fmt.Errorf("project %s: %w", id, err)
	}
	dir, _ := store.ProjectDir(id)
	src, err := os.ReadFile(filepath.Join(dir, "course.md"))
	if err != nil {
		return nil, nil, err
	}
	c, issues := course.Parse(src)
	if len(issues) > 0 {
		return nil, issues, nil
	}
	var ref *reference.Reference
	if c.Front.Mode == "build" {
		ref, err = reference.Load(filepath.Join(dir, "reference.json"))
		if errors.Is(err, os.ErrNotExist) {
			ref = &reference.Reference{Schema: 1, Repos: map[string]reference.Repo{}}
		} else if err != nil {
			return nil, nil, err
		}
	}
	known := map[string]bool{}
	if reg, err := store.LoadConcepts(); err == nil {
		for id := range reg {
			known[id] = true
		}
	}
	assetsDir := filepath.Join(dir, "assets")
	issues = course.Validate(c, ref, known, assetsDir)
	if c.Front.Mode == "plan" && len(repoPaths) > 0 {
		issues = append(issues, course.CheckEdits(c, func(repo, base, path string) (string, error) {
			dir, ok := repoPaths[repo]
			if !ok {
				return "", fmt.Errorf("no --repo-path for %s", repo)
			}
			for _, ref := range []string{"origin/" + base, base} {
				if out, err := gitx.Run(dir, "show", ref+":"+path); err == nil {
					return out, nil
				}
			}
			return "", fmt.Errorf("%s not found at %s", path, base)
		})...)
	}
	if len(issues) > 0 {
		return nil, issues, nil
	}
	screens, err := assets.Downscale(assetsDir, filepath.Join(assetsDir, "web"), MaxScreenWidth)
	if err != nil {
		return nil, nil, err
	}
	p, err := course.Compile(c, ref, course.Meta{ID: id, Status: meta.Status, CreatedAt: meta.CreatedAt, Screens: screens})
	if err != nil {
		return nil, nil, err
	}
	p.Built = time.Now().UTC().Format(time.RFC3339Nano)
	old, _ := store.LoadProject(id) // the previous compile, if any
	if err := fsx.WriteJSON(filepath.Join(dir, "project.json"), p); err != nil {
		return nil, nil, err
	}
	if old != nil {
		// Ticks, notes and answers are stored by step id; keep them on their step when
		// steps were inserted or removed.
		if err := store.MoveSteps(id, course.StepMoves(old, p)); err != nil {
			return nil, nil, err
		}
	}
	meta.Title, meta.Mode, meta.Repos = c.Front.Title, c.Front.Mode, c.Front.Repos
	return p, nil, store.SaveMeta(meta)
}

// Publish compiles the project, marks it active (a done project stays done) and refreshes
// the concept registry and search index.
func Publish(id string, now time.Time, repoPaths map[string]string) (*course.Project, []course.Issue, error) {
	meta, err := store.LoadMeta(id)
	if err != nil {
		return nil, nil, fmt.Errorf("project %s: %w", id, err)
	}
	prev := meta
	if meta.Status == "draft" {
		meta.Status = "active"
	}
	meta.PublishedAt = now.UTC().Format(time.RFC3339)
	if err := store.SaveMeta(meta); err != nil {
		return nil, nil, err
	}
	p, issues, err := Compile(id, repoPaths)
	if err != nil || len(issues) > 0 {
		_ = store.SaveMeta(prev) // stay unpublished when the course does not compile
		return p, issues, err
	}
	if err := store.RebuildConcepts(); err != nil {
		return nil, nil, err
	}
	return p, nil, store.RebuildSearch()
}

// URL is the website address of a project.
func URL(id string) string {
	port := store.DefaultPort
	if info, err := store.LoadServerInfo(); err == nil && info != nil && info.Port > 0 {
		port = info.Port
	}
	return fmt.Sprintf("http://127.0.0.1:%d/#/p/%s", port, id)
}
