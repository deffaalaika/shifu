package web

import (
	"os"
	"os/exec"
	"strings"
	"testing"
)

// TestSearchMarkEscapesBeforeHighlighting runs app.js's mark() in node: matches are found
// in the raw text, so a query can never land inside an HTML entity.
func TestSearchMarkEscapesBeforeHighlighting(t *testing.T) {
	node, err := exec.LookPath("node")
	if err != nil {
		t.Skip("node not installed")
	}
	src, err := os.ReadFile("app.js")
	if err != nil {
		t.Fatal(err)
	}
	js := string(src)
	start := strings.Index(js, "  function mark(text, terms) {")
	if start < 0 {
		t.Fatal("mark() not found in app.js")
	}
	end := strings.Index(js[start:], "\n  }\n")
	fn := js[start : start+end+4]
	escStart := strings.Index(js, "  const esc = ")
	escEnd := strings.Index(js[escStart:], ";\n")
	esc := js[escStart : escStart+escEnd+1]
	script := esc + "\n" + fn + `
const cases = [
  [mark('Tom & Jerry amp', ['amp']), 'Tom &amp; Jerry <mark>amp</mark>'],
  [mark('<b>bold</b>', ['b']), '&lt;<mark>b</mark>&gt;<mark>b</mark>old&lt;/<mark>b</mark>&gt;'],
  [mark('StateFlow keeps state', ['state']), '<mark>State</mark>Flow keeps <mark>state</mark>'],
  [mark('abc', []), 'abc'],
];
for (const [got, want] of cases) { if (got !== want) { console.log('got  ' + got + '\nwant ' + want); process.exit(1); } }
`
	out, err := exec.Command(node, "-e", script).CombinedOutput()
	if err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
}
