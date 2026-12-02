package skill

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

var frontRe = regexp.MustCompile(`(?s)^---\n(.*?)\n---\n`)

func frontField(t *testing.T, doc, field string) string {
	t.Helper()
	m := frontRe.FindStringSubmatch(doc)
	if m == nil {
		t.Fatalf("no frontmatter in:\n%.200s", doc)
	}
	for _, line := range strings.Split(m[1], "\n") {
		if v, ok := strings.CutPrefix(line, field+": "); ok {
			return v
		}
	}
	return ""
}

func TestBaseSkillFrontmatter(t *testing.T) {
	b, err := os.ReadFile("../../skill/SKILL.md")
	if err != nil {
		t.Fatal(err)
	}
	doc := string(b)
	if frontField(t, doc, "name") != "shifu-setup" {
		t.Fatal("base skill name must be shifu-setup")
	}
	if d := frontField(t, doc, "description"); d == "" || len(d) > 1024 {
		t.Fatalf("description length %d", len(d))
	}
	if frontField(t, doc, "disable-model-invocation") != "true" {
		t.Fatal("base skill must only run when invoked")
	}
}

func TestRenderRealSkill(t *testing.T) {
	o := opts(t)
	o.SkillDir = "../../skill"
	if _, err := Render(o); err != nil {
		t.Fatal(err)
	}
	skillMD, _ := os.ReadFile(filepath.Join(o.OutDir, "SKILL.md"))
	doc := string(skillMD)
	if frontField(t, doc, "name") != "shifu" {
		t.Fatal("personal skill name must be shifu")
	}
	if d := frontField(t, doc, "description"); d == "" || len(d) > 1024 {
		t.Fatalf("description length %d", len(d))
	}
	if !strings.Contains(doc, `B="/opt/shifu/bin/shifu"`) || !strings.Contains(doc, "exec \"$B\" guard") {
		t.Fatalf("guard hook not wired:\n%s", doc)
	}
	err := filepath.Walk(o.OutDir, func(p string, info os.FileInfo, err error) error {
		if err != nil || info.IsDir() {
			return err
		}
		b, _ := os.ReadFile(p)
		if strings.Contains(string(b), "<no value>") || strings.Contains(string(b), "{{") {
			t.Errorf("%s has unrendered template text", p)
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	checks := map[string][]string{
		"references/verify.md":          {"./gradlew :app:testDebugUnitTest", "`local.properties`", "Pixel_9_Pro_Fold"},
		"references/commit-strategy.md": {"[{ticket}] {type}: {summary}", "Push after every commit", "naming, tests"},
		"references/persona.md":         {"**id**", "testing, architecture"},
		"references/workflow.md":        {"shifu work clone", "shifu project publish"},
		"references/profile.md":         {"| app |"},
	}
	for file, wants := range checks {
		b, _ := os.ReadFile(filepath.Join(o.OutDir, file))
		for _, w := range wants {
			if !strings.Contains(string(b), w) {
				t.Errorf("%s lacks %q", file, w)
			}
		}
	}
}
