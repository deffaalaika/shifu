package claudesettings

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestAddDirIdempotentAndPreserving(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "settings.json")
	os.WriteFile(path, []byte(`{"model":"opus","permissions":{"allow":["Bash(git status)"]}}`), 0o600)

	changed, err := AddDir(path, "/home/x/.shifu")
	if err != nil || !changed {
		t.Fatalf("first add: %v %v", changed, err)
	}
	changed, err = AddDir(path, "/home/x/.shifu")
	if err != nil || changed {
		t.Fatalf("second add: %v %v", changed, err)
	}
	var m map[string]any
	b, _ := os.ReadFile(path)
	json.Unmarshal(b, &m)
	perms := m["permissions"].(map[string]any)
	if m["model"] != "opus" || len(perms["allow"].([]any)) != 1 || len(perms["additionalDirectories"].([]any)) != 1 {
		t.Fatalf("settings = %s", b)
	}
	entries, _ := os.ReadDir(dir)
	backups := 0
	for _, e := range entries {
		if strings.HasPrefix(e.Name(), "settings.json.bak-shifu-") {
			backups++
		}
	}
	if backups != 1 {
		t.Fatalf("backups = %d, want 1", backups)
	}
}

func TestAddDirCreatesFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "sub", "settings.json")
	if changed, err := AddDir(path, "/d"); err != nil || !changed {
		t.Fatalf("%v %v", changed, err)
	}
	if b, _ := os.ReadFile(path); !strings.Contains(string(b), `"/d"`) {
		t.Fatalf("settings = %s", b)
	}
}

func TestAddDirKeepsSymlinkAndText(t *testing.T) {
	dir := t.TempDir()
	real := filepath.Join(dir, "dotfiles-settings.json")
	os.WriteFile(real, []byte(`{"hooks":{"Stop":[{"hooks":[{"type":"command","command":"a && b > c"}]}]}}`), 0o600)
	link := filepath.Join(dir, "settings.json")
	if err := os.Symlink(real, link); err != nil {
		t.Fatal(err)
	}
	if _, err := AddDir(link, "/x/.shifu"); err != nil {
		t.Fatal(err)
	}
	if fi, _ := os.Lstat(link); fi.Mode()&os.ModeSymlink == 0 {
		t.Fatal("settings.json symlink was replaced by a file")
	}
	b, _ := os.ReadFile(real)
	if !strings.Contains(string(b), `"a && b > c"`) || !strings.Contains(string(b), "/x/.shifu") {
		t.Fatalf("settings rewritten wrongly:\n%s", b)
	}
}
