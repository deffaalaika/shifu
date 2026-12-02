// Package claudesettings edits Claude Code's settings.json carefully: one key, a backup,
// everything else kept.
package claudesettings

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"time"

	"github.com/deffaalaika/shifu/internal/fsx"
)

// AddDir adds dir to permissions.additionalDirectories so Claude Code does not ask before
// every write there. It reports whether the file changed.
func AddDir(settingsPath, dir string) (bool, error) {
	raw, err := os.ReadFile(settingsPath)
	existed := err == nil
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return false, err
	}
	m := map[string]any{}
	if existed && len(raw) > 0 {
		if err := json.Unmarshal(raw, &m); err != nil {
			return false, fmt.Errorf("%s is not valid JSON, so it was left alone: %v", settingsPath, err)
		}
	}
	perms, _ := m["permissions"].(map[string]any)
	if perms == nil {
		perms = map[string]any{}
	}
	dirs, _ := perms["additionalDirectories"].([]any)
	for _, d := range dirs {
		if s, ok := d.(string); ok && s == dir {
			return false, nil
		}
	}
	perms["additionalDirectories"] = append(dirs, dir)
	m["permissions"] = perms
	if existed {
		backup := settingsPath + ".bak-shifu-" + time.Now().UTC().Format("20060102-150405")
		if err := os.WriteFile(backup, raw, 0o600); err != nil {
			return false, err
		}
	}
	out, err := json.MarshalIndent(m, "", "  ")
	if err != nil {
		return false, err
	}
	return true, fsx.WriteFileAtomic(settingsPath, append(out, '\n'), 0o600)
}
