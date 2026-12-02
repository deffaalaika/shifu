package skill

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/deffaalaika/shifu/internal/profile"
)

func opts(t *testing.T) Options {
	t.Helper()
	a, err := profile.Load("testdata/answers.json")
	if err != nil {
		t.Fatal(err)
	}
	home, _ := filepath.EvalSymlinks(t.TempDir())
	os.MkdirAll(filepath.Join(home, "profile", "repos"), 0o700)
	os.WriteFile(filepath.Join(home, "profile", "repos", "app.md"), []byte("# app notes\n"), 0o600)
	return Options{Answers: a, SkillDir: "testdata/skill", OutDir: filepath.Join(t.TempDir(), "skills", "shifu"),
		Bin: "/opt/shifu/bin/shifu", Home: home, Version: "v0.1.0", Now: time.Date(2026, 12, 2, 0, 0, 0, 0, time.UTC)}
}

func read(t *testing.T, path string) string {
	t.Helper()
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

func TestRenderSample(t *testing.T) {
	o := opts(t)
	if _, err := Render(o); err != nil {
		t.Fatal(err)
	}
	skill := read(t, filepath.Join(o.OutDir, "SKILL.md"))
	for _, want := range []string{"name: shifu", "/opt/shifu/bin/shifu", "port 4747", "android, generic", "app (build) notes: repos/app.md"} {
		if !strings.Contains(skill, want) {
			t.Errorf("SKILL.md lacks %q:\n%s", want, skill)
		}
	}
	if got := read(t, filepath.Join(o.OutDir, "references", "workflow.md")); got != "Workflow for Deffa in id\n" {
		t.Errorf("workflow.md = %q", got)
	}
	for _, f := range []string{"references/course-format.md", "references/playbooks/android.md", "references/playbooks/generic.md",
		"references/repos/app.md", "references/lessons.md", "custom.md", ".shifu.json"} {
		if _, err := os.Stat(filepath.Join(o.OutDir, f)); err != nil {
			t.Errorf("missing %s", f)
		}
	}
	if _, err := os.Stat(filepath.Join(o.OutDir, "references", "playbooks", "web.md")); err == nil {
		t.Error("web playbook copied although no role or repo uses it")
	}
}

func TestRenderKeepsCustomAndLessons(t *testing.T) {
	o := opts(t)
	if _, err := Render(o); err != nil {
		t.Fatal(err)
	}
	os.WriteFile(filepath.Join(o.OutDir, "custom.md"), []byte("my own rule\n"), 0o600)
	os.WriteFile(filepath.Join(o.Home, "profile", "lessons.md"), []byte("- lesson one\n"), 0o600)
	if _, err := Render(o); err != nil {
		t.Fatal(err)
	}
	if got := read(t, filepath.Join(o.OutDir, "custom.md")); got != "my own rule\n" {
		t.Fatalf("custom.md = %q", got)
	}
	if got := read(t, filepath.Join(o.OutDir, "references", "lessons.md")); got != "- lesson one\n" {
		t.Fatalf("lessons.md = %q", got)
	}
	backups, _ := os.ReadDir(filepath.Join(o.Home, "backups"))
	if len(backups) != 1 {
		t.Fatalf("backups = %d, want 1", len(backups))
	}
}

func TestRenderRejectsInvalidAnswers(t *testing.T) {
	o := opts(t)
	o.Answers.You.Tone = "loud"
	if _, err := Render(o); err == nil {
		t.Fatal("rendered with invalid answers")
	}
}

func TestRenderLeavesNoSecondSkillBeside(t *testing.T) {
	o := opts(t)
	skills := filepath.Dir(o.OutDir)
	stale := o.OutDir + ".tmp-20261201-000000" // left by an interrupted render of an older version
	os.MkdirAll(stale, 0o755)
	os.WriteFile(filepath.Join(stale, "SKILL.md"), []byte("---\nname: shifu\n---\n"), 0o644)
	if _, err := Render(o); err != nil {
		t.Fatal(err)
	}
	entries, _ := os.ReadDir(skills)
	for _, e := range entries {
		if e.Name() != "shifu" {
			t.Errorf("%s left in the skills folder: Claude Code would load it as a second skill", e.Name())
		}
	}
}
