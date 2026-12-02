package course

import (
	"bytes"
	"fmt"
	"html"
	"regexp"
	"strings"

	"github.com/alecthomas/chroma/v2"
	chromahtml "github.com/alecthomas/chroma/v2/formatters/html"
	"github.com/alecthomas/chroma/v2/lexers"
	"github.com/yuin/goldmark"
	highlighting "github.com/yuin/goldmark-highlighting/v2"
	"github.com/yuin/goldmark/extension"
)

var md = goldmark.New(
	goldmark.WithExtensions(
		extension.GFM,
		highlighting.NewHighlighting(highlighting.WithFormatOptions(chromahtml.WithClasses(true))),
	),
)

// Markdown renders GitHub-flavored Markdown to HTML. Raw HTML in the input is dropped and
// fenced code is highlighted with chroma CSS classes.
func Markdown(src string) string {
	if strings.TrimSpace(src) == "" {
		return ""
	}
	var buf bytes.Buffer
	if err := md.Convert([]byte(src), &buf); err != nil {
		return "<pre>" + html.EscapeString(src) + "</pre>"
	}
	return buf.String()
}

var singleParagraph = regexp.MustCompile(`^<p>([\s\S]*)</p>\n?$`)

// inline renders Markdown and unwraps a lone paragraph, for headings and list items.
func inline(src string) string {
	out := Markdown(src)
	if m := singleParagraph.FindStringSubmatch(out); m != nil && !strings.Contains(m[1], "<p>") {
		return m[1]
	}
	return out
}

// Highlight returns one HTML string per line of code, with chroma CSS classes.
func Highlight(lang, code string) []string {
	src := strings.TrimSuffix(code, "\n")
	want := strings.Count(src, "\n") + 1
	lexer := lexers.Get(lang)
	if lexer == nil {
		lexer = lexers.Fallback
	}
	it, err := chroma.Coalesce(lexer).Tokenise(nil, src)
	if err != nil {
		out := strings.Split(src, "\n")
		for i := range out {
			out[i] = html.EscapeString(out[i])
		}
		return out
	}
	lines := make([]string, 0, want)
	var cur strings.Builder
	for _, tok := range it.Tokens() {
		cls := classFor(tok.Type)
		for i, part := range strings.Split(tok.Value, "\n") {
			if i > 0 {
				lines = append(lines, cur.String())
				cur.Reset()
			}
			if part == "" {
				continue
			}
			if cls == "" {
				cur.WriteString(html.EscapeString(part))
			} else {
				fmt.Fprintf(&cur, `<span class="%s">%s</span>`, cls, html.EscapeString(part))
			}
		}
	}
	lines = append(lines, cur.String())
	for len(lines) > want && lines[len(lines)-1] == "" {
		lines = lines[:len(lines)-1]
	}
	for len(lines) < want {
		lines = append(lines, "")
	}
	return lines
}

func classFor(t chroma.TokenType) string {
	switch t {
	case chroma.Text, chroma.TextWhitespace, chroma.Background:
		return ""
	}
	for _, c := range []chroma.TokenType{t, t.SubCategory(), t.Category()} {
		if cls, ok := chroma.StandardTypes[c]; ok && cls != "" && cls != "w" {
			return cls
		}
	}
	return ""
}

var shellSafe = regexp.MustCompile(`^[A-Za-z0-9_./:@%+=,-]+$`)

// shellQuote quotes s for a POSIX shell, leaving simple words untouched.
func shellQuote(s string) string {
	if shellSafe.MatchString(s) {
		return s
	}
	return "'" + strings.ReplaceAll(s, "'", `'\''`) + "'"
}
