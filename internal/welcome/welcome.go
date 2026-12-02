// Package welcome publishes the built-in "Welcome to shifu" page: a small, complete course
// that shows a new developer how to read every other one.
package welcome

import (
	"embed"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/deffaalaika/shifu/internal/fsx"
	"github.com/deffaalaika/shifu/internal/pipeline"
	"github.com/deffaalaika/shifu/internal/store"
)

// ID is the welcome project's id.
const ID = "welcome"

//go:embed course.md reference.json
var files embed.FS

// Publish writes (or refreshes) the welcome project and publishes it. Progress is kept.
func Publish(now time.Time) (string, error) {
	dir, err := store.ProjectDir(ID)
	if err != nil {
		return "", err
	}
	if err := os.MkdirAll(filepath.Join(dir, "assets"), 0o700); err != nil {
		return "", err
	}
	for _, name := range []string{"course.md", "reference.json"} {
		data, err := files.ReadFile(name)
		if err != nil {
			return "", err
		}
		if err := fsx.WriteFileAtomic(filepath.Join(dir, name), data, 0o600); err != nil {
			return "", err
		}
	}
	if _, err := store.LoadMeta(ID); err != nil {
		m := store.Meta{ID: ID, Title: "Welcome to shifu", Mode: "build", Status: "draft", CreatedAt: now.UTC().Format(time.RFC3339)}
		if err := store.SaveMeta(m); err != nil {
			return "", err
		}
	}
	_, issues, err := pipeline.Publish(ID, now, nil)
	if err != nil {
		return "", err
	}
	if len(issues) > 0 {
		return "", fmt.Errorf("built-in welcome course is invalid: %+v", issues)
	}
	return ID, nil
}
