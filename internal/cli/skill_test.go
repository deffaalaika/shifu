package cli

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestProfileCheck(t *testing.T) {
	if code, out, _ := run(t, "profile", "check", "--file", "../skill/testdata/answers.json"); code != 0 || !strings.Contains(out, `"ok": true`) {
		t.Fatalf("valid answers: exit %d %s", code, out)
	}
	bad := filepath.Join(t.TempDir(), "a.json")
	os.WriteFile(bad, []byte(`{"schema":1,"you":{"tone":"loud"}}`), 0o600)
	if code, out, _ := run(t, "profile", "check", "--file", bad); code != 2 || !strings.Contains(out, "you.tone") {
		t.Fatalf("invalid answers: exit %d %s", code, out)
	}
}

func TestSkillRender(t *testing.T) {
	home, _ := filepath.EvalSymlinks(t.TempDir())
	t.Setenv("SHIFU_HOME", home)
	os.MkdirAll(filepath.Join(home, "profile"), 0o700)
	b, _ := os.ReadFile("../skill/testdata/answers.json")
	os.WriteFile(filepath.Join(home, "profile", "answers.json"), b, 0o600)
	out := filepath.Join(t.TempDir(), "shifu")
	code, stdout, errOut := run(t, "skill", "render", "--out", out, "--skill-dir", "../skill/testdata/skill")
	if code != 0 {
		t.Fatalf("exit %d: %s %s", code, stdout, errOut)
	}
	if _, err := os.Stat(filepath.Join(out, "SKILL.md")); err != nil {
		t.Fatal("SKILL.md not rendered")
	}
}

func TestClaudeSettingsAddDir(t *testing.T) {
	settings := filepath.Join(t.TempDir(), "settings.json")
	code, out, _ := run(t, "claude-settings", "add-dir", "/x/.shifu", "--settings", settings)
	if code != 0 || !strings.Contains(out, `"changed": true`) {
		t.Fatalf("exit %d %s", code, out)
	}
}
