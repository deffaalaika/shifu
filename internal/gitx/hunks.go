package gitx

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
)

// Line is one line of a hunk. Op is ' ' (context), '+' (added) or '-' (removed).
type Line struct {
	Op   byte   `json:"op"`
	Text string `json:"text"`
}

// Hunk is one @@ section of a unified diff.
type Hunk struct {
	OldStart int    `json:"oldStart"`
	OldLines int    `json:"oldLines"`
	NewStart int    `json:"newStart"`
	NewLines int    `json:"newLines"`
	Lines    []Line `json:"lines"`
}

var hunkHeader = regexp.MustCompile(`^@@ -(\d+)(?:,(\d+))? \+(\d+)(?:,(\d+))? @@`)

// ParseHunks parses the @@ sections of a single-file unified diff. Header lines before
// the first hunk are ignored; "\ No newline at end of file" markers are skipped.
func ParseHunks(diff string) ([]Hunk, error) {
	var hunks []Hunk
	var cur *Hunk
	lines := strings.Split(strings.TrimSuffix(diff, "\n"), "\n")
	if diff == "" {
		return nil, nil
	}
	for _, l := range lines {
		if strings.HasPrefix(l, "@@") {
			m := hunkHeader.FindStringSubmatch(l)
			if m == nil {
				return nil, fmt.Errorf("malformed hunk header %q", l)
			}
			hunks = append(hunks, Hunk{
				OldStart: atoi(m[1]), OldLines: count(m[2]),
				NewStart: atoi(m[3]), NewLines: count(m[4]),
			})
			cur = &hunks[len(hunks)-1]
			continue
		}
		if cur == nil {
			continue // file header lines
		}
		if strings.HasPrefix(l, `\`) {
			continue
		}
		if l == "" {
			cur.Lines = append(cur.Lines, Line{Op: ' '})
			continue
		}
		switch l[0] {
		case ' ', '+', '-':
			cur.Lines = append(cur.Lines, Line{Op: l[0], Text: l[1:]})
		default:
			return nil, fmt.Errorf("unexpected diff line %q", l)
		}
	}
	return hunks, nil
}

func atoi(s string) int {
	n, _ := strconv.Atoi(s)
	return n
}

func count(s string) int {
	if s == "" {
		return 1
	}
	return atoi(s)
}
