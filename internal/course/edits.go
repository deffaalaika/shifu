package course

import (
	"fmt"
	"strings"
)

// CheckEdits verifies plan-mode @edit blocks against the developer's repo: every find text
// must occur exactly once in the file as it will be when that step runs (the base version,
// with the course's earlier @file and @edit steps applied). read returns a file at a base.
func CheckEdits(c *Course, read func(repo, base, path string) (string, error)) []Issue {
	if c.Front.Mode != "plan" {
		return nil
	}
	bases := map[string]string{}
	for _, r := range c.Front.Repos {
		bases[r.Name] = r.Base
	}
	type key struct{ repo, path string }
	current := map[key]string{}
	var issues []Issue
	add := func(line int, code, format string, a ...any) {
		issues = append(issues, Issue{Line: line, Code: code, Msg: fmt.Sprintf(format, a...)})
	}
	for _, m := range c.Modules {
		for _, s := range m.Steps {
			for _, d := range s.Directives {
				k := key{m.Repo, d.Path}
				switch d.Kind {
				case "file":
					if len(d.Blocks) == 1 {
						current[k] = d.Blocks[0].Body + "\n"
					}
				case "edit":
					if len(d.Blocks) != 2 {
						continue
					}
					text, ok := current[k]
					if !ok {
						t, err := read(m.Repo, bases[m.Repo], d.Path)
						if err != nil {
							add(d.Line, "edit-find-missing", "cannot read %s at %s: %v", d.Path, bases[m.Repo], err)
							continue
						}
						text = strings.ReplaceAll(t, "\r\n", "\n")
					}
					find := strings.ReplaceAll(d.Blocks[0].Body, "\r\n", "\n")
					switch n := strings.Count(text, find); {
					case n == 0:
						add(d.Line, "edit-find-missing", "the text to find for %s does not occur in that file at this point", d.Path)
					case n > 1:
						add(d.Line, "edit-find-ambiguous", "the text to find for %s occurs %d times; include more surrounding lines", d.Path, n)
					default:
						current[k] = strings.Replace(text, find, d.Blocks[1].Body, 1)
					}
				}
			}
		}
	}
	return issues
}
