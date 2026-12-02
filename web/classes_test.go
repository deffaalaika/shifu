package web

import (
	"os"
	"regexp"
	"strings"
	"testing"

	"github.com/alecthomas/chroma/v2"
)

var (
	cssClassRe = regexp.MustCompile(`\.([a-zA-Z][\w-]*)`)
	jsClassRe  = regexp.MustCompile(`class="([^"]+)"`)
)

// TestLayoutClassesDoNotCollideWithChroma guards against a page class (say .sb) also being a
// syntax-token class, which once gave every `sb` token inside code blocks the step's margin.
func TestLayoutClassesDoNotCollideWithChroma(t *testing.T) {
	tokens := map[string]bool{}
	for _, cls := range chroma.StandardTypes {
		if cls != "" {
			tokens[cls] = true
		}
	}
	css, err := os.ReadFile("app.css")
	if err != nil {
		t.Fatal(err)
	}
	for _, line := range strings.Split(string(css), "\n") {
		if strings.HasPrefix(line, ":is(.src, .chroma)") { // the scoped syntax theme itself
			continue
		}
		selector, _, _ := strings.Cut(line, "{")
		for _, m := range cssClassRe.FindAllStringSubmatch(selector, -1) {
			if tokens[m[1]] && !strings.Contains(selector, ".side ."+m[1]) && !strings.Contains(selector, ".clist ."+m[1]) && !strings.Contains(selector, ".hits ."+m[1]) {
				t.Errorf("app.css: .%s is also a chroma token class (%q)", m[1], strings.TrimSpace(selector))
			}
		}
	}
	js, err := os.ReadFile("app.js")
	if err != nil {
		t.Fatal(err)
	}
	for _, m := range jsClassRe.FindAllStringSubmatch(string(js), -1) {
		for _, cls := range strings.Fields(m[1]) {
			if tokens[cls] && cls != "n" && cls != "w" {
				t.Errorf("app.js: class %q is also a chroma token class", cls)
			}
		}
	}
}
