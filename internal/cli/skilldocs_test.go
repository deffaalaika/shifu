package cli

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

var (
	fenceRe  = regexp.MustCompile("(?s)```[a-z]*\n(.*?)```")
	inlineRe = regexp.MustCompile("`([^`\n]+)`")
	cmdRe    = regexp.MustCompile(`(?:^|[\s"(])shifu ([a-z][a-z-]*)(?: ([a-z][a-z-]*))?`)
)

// TestSkillDocsUseRealCommands keeps the skill's instructions honest: every `shifu <cmd> <sub>`
// written in code in the skill files must exist in the CLI.
func TestSkillDocsUseRealCommands(t *testing.T) {
	cmds := commands()
	subs := subcommands()
	checked := 0
	err := filepath.Walk("../../skill", func(path string, info os.FileInfo, err error) error {
		if err != nil || info.IsDir() || !(strings.HasSuffix(path, ".md") || strings.HasSuffix(path, ".tmpl")) {
			return err
		}
		b, _ := os.ReadFile(path)
		var code []string
		for _, m := range fenceRe.FindAllStringSubmatch(string(b), -1) {
			code = append(code, m[1])
		}
		for _, m := range inlineRe.FindAllStringSubmatch(string(b), -1) {
			code = append(code, m[1])
		}
		for _, c := range code {
			for _, m := range cmdRe.FindAllStringSubmatch(c, -1) {
				checked++
				name, sub := m[1], m[2]
				if _, ok := cmds[name]; !ok {
					t.Errorf("%s: unknown command `shifu %s`", path, name)
					continue
				}
				if s, has := subs[name]; has && sub != "" {
					if _, ok := s[sub]; !ok {
						t.Errorf("%s: unknown subcommand `shifu %s %s`", path, name, sub)
					}
				}
			}
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if checked < 20 {
		t.Fatalf("only %d commands found in the skill files; the scan is broken", checked)
	}
}
