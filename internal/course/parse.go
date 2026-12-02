package course

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"

	"gopkg.in/yaml.v3"
)

type node struct {
	level      int // heading level, 0 for other lines
	text       string
	raw        string
	line       int
	fence      bool // part of a fenced block (delimiters included)
	fenceOpen  bool
	fenceClose bool
	lang       string
}

type sub struct {
	title string
	line  int
	nodes []node
}

var (
	headingRe     = regexp.MustCompile(`^(#{1,6})[ \t]+(.+?)[ \t]*$`)
	closingHashes = regexp.MustCompile(`[ \t]+#+$`)
	fenceOpenRe   = regexp.MustCompile("^ {0,3}(`{3,}|~{3,})(.*)$")
	fenceCloseRe  = regexp.MustCompile("^ {0,3}(`{3,}|~{3,})[ \t]*$")
	directiveRe   = regexp.MustCompile(`^[ \t]*@([a-z][a-z-]*)(?:[ \t]+(.*?))?[ \t]*$`)
	optionRe      = regexp.MustCompile(`^[ \t]*[-*+][ \t]+\[([ xX])\][ \t]+(.*)$`)
	bulletRe      = regexp.MustCompile(`^[ \t]*[-*+][ \t]+(.*)$`)
	codeArgRe     = regexp.MustCompile(`^(.*?)(?:#(\d+))?$`)
)

type parser struct {
	issues []Issue
}

func (p *parser) issue(line int, code, format string, a ...any) {
	p.issues = append(p.issues, Issue{Line: line, Code: code, Msg: fmt.Sprintf(format, a...)})
}

// Parse reads a course.md file. It always returns a Course (possibly partial) and the
// problems found; an empty issue list means the file is well formed.
func Parse(src []byte) (*Course, []Issue) {
	p := &parser{}
	c := &Course{}
	text := strings.ReplaceAll(string(src), "\r\n", "\n")

	body, offset, ok := p.frontmatter(text, c)
	if !ok {
		return c, p.issues
	}
	nodes := tokenize(body, offset)
	pre, sections := split(nodes, 1)
	if hasContent(pre) {
		p.issue(firstContentLine(pre), "stray-content", "text before the first # section is not part of any section")
	}
	seen := map[string]bool{}
	for _, s := range sections {
		lower := strings.ToLower(s.title)
		switch {
		case lower == "overview" || lower == "setup":
			if seen[lower] {
				p.issue(s.line, "duplicate-section", "# %s appears more than once", s.title)
			}
			seen[lower] = true
			sec := p.section(s)
			if lower == "overview" {
				c.Overview = sec
			} else {
				c.Setup = sec
			}
		case strings.HasPrefix(lower, "module:"):
			c.Modules = append(c.Modules, p.module(s, c.Front))
		case strings.HasPrefix(lower, "pull request:"):
			c.PR = &PR{Title: strings.TrimSpace(s.title[len("pull request:"):]), Body: p.plain(s.nodes)}
		case lower == "practice":
			c.Practice = p.practice(s)
		case lower == "concepts":
			c.Concepts = append(c.Concepts, p.concepts(s)...)
		default:
			p.issue(s.line, "unknown-section", "unknown section %q", "# "+s.title)
		}
	}
	return c, p.issues
}

func (p *parser) frontmatter(text string, c *Course) (string, int, bool) {
	if !strings.HasPrefix(text, "---\n") {
		p.issue(1, "frontmatter", "the file must start with YAML frontmatter between --- lines")
		return "", 0, false
	}
	rest := text[4:]
	end := strings.Index(rest, "\n---\n")
	var yamlText, body string
	if end >= 0 {
		yamlText, body = rest[:end], rest[end+5:]
	} else if strings.HasSuffix(rest, "\n---") {
		yamlText = strings.TrimSuffix(rest, "\n---")
	} else {
		p.issue(1, "frontmatter", "frontmatter is not closed with a --- line")
		return "", 0, false
	}
	if err := yaml.Unmarshal([]byte(yamlText), &c.Front); err != nil {
		p.issue(1, "frontmatter", "frontmatter is not valid YAML: %v", err)
		return "", 0, false
	}
	if c.Front.Language == "" {
		c.Front.Language = "en"
	}
	offset := strings.Count(yamlText, "\n") + 3 // opening ---, yaml lines, closing ---
	return body, offset, true
}

func tokenize(body string, offset int) []node {
	lines := strings.Split(body, "\n")
	if len(lines) > 0 && lines[len(lines)-1] == "" {
		lines = lines[:len(lines)-1]
	}
	var out []node
	inFence := false
	var fenceChar byte
	var fenceLen int
	for i, l := range lines {
		n := node{raw: l, line: offset + i + 1}
		switch {
		case inFence:
			n.fence = true
			if m := fenceCloseRe.FindStringSubmatch(l); m != nil && m[1][0] == fenceChar && len(m[1]) >= fenceLen {
				n.fenceClose = true
				inFence = false
			}
		case fenceOpenRe.MatchString(l):
			m := fenceOpenRe.FindStringSubmatch(l)
			if m[1][0] == '`' && strings.Contains(m[2], "`") {
				break // not a fence: backticks in the info string
			}
			inFence, fenceChar, fenceLen = true, m[1][0], len(m[1])
			n.fence, n.fenceOpen = true, true
			if f := strings.Fields(m[2]); len(f) > 0 {
				n.lang = f[0]
			}
		default:
			if m := headingRe.FindStringSubmatch(l); m != nil {
				n.level = len(m[1])
				n.text = strings.TrimSpace(closingHashes.ReplaceAllString(m[2], ""))
			}
		}
		out = append(out, n)
	}
	return out
}

// split cuts nodes at headings of exactly level; deeper headings stay inside the parts.
func split(nodes []node, level int) ([]node, []sub) {
	var pre []node
	var subs []sub
	for _, n := range nodes {
		if n.level == level {
			subs = append(subs, sub{title: n.text, line: n.line})
			continue
		}
		if n.level > 0 && n.level < level {
			continue // shallower headings never reach here in well-formed input
		}
		if len(subs) == 0 {
			pre = append(pre, n)
		} else {
			subs[len(subs)-1].nodes = append(subs[len(subs)-1].nodes, n)
		}
	}
	return pre, subs
}

type rawDirective struct {
	name, arg string
	line      int
	blocks    []Fence
}

// directives removes directive lines (and the fences that @file/@edit capture) from nodes.
func (p *parser) directives(nodes []node, allowed map[string]bool) ([]node, []*rawDirective) {
	var rest []node
	var ds []*rawDirective
	var target *rawDirective
	pending := 0
	for i := 0; i < len(nodes); i++ {
		n := nodes[i]
		if n.fenceOpen && pending > 0 {
			var body []string
			j := i + 1
			for ; j < len(nodes) && !nodes[j].fenceClose; j++ {
				body = append(body, nodes[j].raw)
			}
			target.blocks = append(target.blocks, Fence{Lang: n.lang, Body: strings.Join(body, "\n")})
			pending--
			i = j
			continue
		}
		if !n.fence && n.level == 0 {
			if m := directiveRe.FindStringSubmatch(n.raw); m != nil {
				name := m[1]
				if !allowed[name] {
					p.issue(n.line, "bad-directive", "@%s is not allowed here", name)
					continue
				}
				d := &rawDirective{name: name, arg: m[2], line: n.line}
				ds = append(ds, d)
				switch name {
				case "file":
					target, pending = d, 1
				case "edit":
					target, pending = d, 2
				}
				continue
			}
		}
		rest = append(rest, n)
	}
	return rest, ds
}

func (p *parser) section(s sub) Section {
	rest, ds := p.directives(s.nodes, map[string]bool{"screen": true})
	sec := Section{Markdown: markdown(rest), Line: s.line}
	for _, d := range ds {
		file, caption, _ := strings.Cut(d.arg, " ")
		if file == "" {
			p.issue(d.line, "bad-directive", "@screen needs a file name")
			continue
		}
		sec.Screens = append(sec.Screens, Screen{File: file, Caption: strings.TrimSpace(caption)})
	}
	return sec
}

func (p *parser) plain(nodes []node) string {
	rest, _ := p.directives(nodes, map[string]bool{})
	return markdown(rest)
}

func (p *parser) module(s sub, front Front) Module {
	m := Module{Title: strings.TrimSpace(s.title[len("module:"):]), Line: s.line}
	if len(front.Repos) > 0 {
		m.Repo = front.Repos[0].Name
	}
	pre, parts := split(s.nodes, 2)
	rest, ds := p.directives(pre, map[string]bool{"repo": true})
	for _, d := range ds {
		m.Repo = strings.TrimSpace(d.arg)
	}
	m.Goal = markdown(rest)
	for _, part := range parts {
		lower := strings.ToLower(part.title)
		switch {
		case strings.HasPrefix(lower, "step:"):
			m.Steps = append(m.Steps, p.step(part))
		case lower == "commit":
			if m.Commit != nil {
				p.issue(part.line, "duplicate-section", "## Commit appears more than once in this module")
			}
			m.Commit = p.commit(part)
		case lower == "reviewer asks":
			m.Reviewer = append(m.Reviewer, p.reviewer(part)...)
		default:
			p.issue(part.line, "unknown-section", "unknown module section %q", "## "+part.title)
		}
	}
	return m
}

var stepDirectives = map[string]bool{"code": true, "generated": true, "delete": true, "file": true, "edit": true, "concepts": true}

func (p *parser) step(s sub) Step {
	st := Step{Title: strings.TrimSpace(s.title[len("step:"):]), Line: s.line}
	rest, ds := p.directives(s.nodes, stepDirectives)
	for _, d := range ds {
		switch d.name {
		case "concepts":
			for _, id := range strings.Split(d.arg, ",") {
				if id = strings.TrimSpace(id); id != "" {
					st.Concepts = append(st.Concepts, id)
				}
			}
		case "code":
			m := codeArgRe.FindStringSubmatch(strings.TrimSpace(d.arg))
			dir := Directive{Kind: "code", Path: strings.TrimSpace(m[1]), Line: d.line}
			if m[2] != "" {
				dir.Hunk, _ = strconv.Atoi(m[2])
			}
			if dir.Path == "" {
				p.issue(d.line, "bad-directive", "@code needs a path")
				continue
			}
			st.Directives = append(st.Directives, dir)
		default:
			path := strings.TrimSpace(d.arg)
			if path == "" {
				p.issue(d.line, "bad-directive", "@%s needs a path", d.name)
				continue
			}
			st.Directives = append(st.Directives, Directive{Kind: d.name, Path: path, Blocks: d.blocks, Line: d.line})
		}
	}
	pre, parts := split(rest, 3)
	if hasContent(pre) {
		p.issue(firstContentLine(pre), "stray-content", "put step text under ### What, ### Why, ### Verify or ### Watch out")
	}
	for _, part := range parts {
		md := markdown(part.nodes)
		switch strings.ToLower(part.title) {
		case "what":
			st.What = md
		case "why":
			st.Why = md
		case "verify", "check":
			st.Verify = md
		case "watch out":
			st.Watch = md
		default:
			p.issue(part.line, "unknown-section", "unknown step section %q", "### "+part.title)
		}
	}
	return st
}

func (p *parser) commit(s sub) *Commit {
	c := &Commit{Line: s.line}
	rest, ds := p.directives(s.nodes, map[string]bool{"push": true, "message": true})
	for _, d := range ds {
		arg := strings.TrimSpace(d.arg)
		switch d.name {
		case "push":
			if arg != "now" && arg != "later" {
				p.issue(d.line, "bad-directive", "@push must be now or later")
				continue
			}
			c.Push = arg
		case "message":
			c.Message = arg
		}
	}
	pre, parts := split(rest, 3)
	if hasContent(pre) {
		p.issue(firstContentLine(pre), "stray-content", "put commit text under ### Why here or ### Push")
	}
	for _, part := range parts {
		switch strings.ToLower(part.title) {
		case "why here":
			c.WhyHere = markdown(part.nodes)
		case "push":
			c.PushWhy = markdown(part.nodes)
		default:
			p.issue(part.line, "unknown-section", "unknown commit section %q", "### "+part.title)
		}
	}
	return c
}

func (p *parser) reviewer(s sub) []QA {
	pre, parts := split(s.nodes, 3)
	if hasContent(pre) {
		p.issue(firstContentLine(pre), "stray-content", "write each reviewer question as a ### heading")
	}
	var out []QA
	for _, part := range parts {
		out = append(out, QA{Q: part.title, A: p.plain(part.nodes)})
	}
	return out
}

func (p *parser) practice(s sub) *Practice {
	pr := &Practice{}
	pre, parts := split(s.nodes, 2)
	if hasContent(pre) {
		p.issue(firstContentLine(pre), "stray-content", "practice holds ## Quiz: and ## Essay: sections only")
	}
	for _, part := range parts {
		lower := strings.ToLower(part.title)
		switch {
		case strings.HasPrefix(lower, "quiz:"):
			pr.Quiz = append(pr.Quiz, p.quiz(part))
		case strings.HasPrefix(lower, "essay:"):
			pr.Essays = append(pr.Essays, p.essay(part))
		default:
			p.issue(part.line, "unknown-section", "unknown practice section %q", "## "+part.title)
		}
	}
	return pr
}

func (p *parser) quiz(s sub) Quiz {
	q := Quiz{Q: strings.TrimSpace(s.title[len("quiz:"):]), Line: s.line}
	pre, parts := split(s.nodes, 3)
	var extra []node
	for _, n := range pre {
		if !n.fence && n.level == 0 {
			if m := optionRe.FindStringSubmatch(n.raw); m != nil {
				q.Options = append(q.Options, Option{Text: strings.TrimSpace(m[2]), Correct: m[1] != " "})
				continue
			}
		}
		extra = append(extra, n)
	}
	if body := markdown(extra); body != "" {
		q.Q += "\n\n" + body
	}
	for _, part := range parts {
		if strings.ToLower(part.title) == "explain" {
			q.Explain = markdown(part.nodes)
		} else {
			p.issue(part.line, "unknown-section", "unknown quiz section %q", "### "+part.title)
		}
	}
	return q
}

func (p *parser) essay(s sub) Essay {
	e := Essay{Q: strings.TrimSpace(s.title[len("essay:"):]), Line: s.line}
	pre, parts := split(s.nodes, 3)
	if body := markdown(pre); body != "" {
		e.Q += "\n\n" + body
	}
	for _, part := range parts {
		switch strings.ToLower(part.title) {
		case "key points":
			for _, n := range part.nodes {
				if m := bulletRe.FindStringSubmatch(n.raw); m != nil && !n.fence {
					e.KeyPoints = append(e.KeyPoints, strings.TrimSpace(m[1]))
				}
			}
		case "model answer":
			e.Model = markdown(part.nodes)
		default:
			p.issue(part.line, "unknown-section", "unknown essay section %q", "### "+part.title)
		}
	}
	return e
}

func (p *parser) concepts(s sub) []ConceptDef {
	pre, parts := split(s.nodes, 2)
	if hasContent(pre) {
		p.issue(firstContentLine(pre), "stray-content", "write each concept as ## <id>: <Title>")
	}
	var out []ConceptDef
	for _, part := range parts {
		id, title, ok := strings.Cut(part.title, ":")
		if !ok {
			p.issue(part.line, "bad-concept", "concept heading must be '## <id>: <Title>'")
			continue
		}
		out = append(out, ConceptDef{ID: strings.TrimSpace(id), Title: strings.TrimSpace(title), Body: p.plain(part.nodes), Line: part.line})
	}
	return out
}

func markdown(nodes []node) string {
	lines := make([]string, len(nodes))
	for i, n := range nodes {
		lines[i] = n.raw
	}
	start, end := 0, len(lines)
	for start < end && strings.TrimSpace(lines[start]) == "" {
		start++
	}
	for end > start && strings.TrimSpace(lines[end-1]) == "" {
		end--
	}
	return strings.Join(lines[start:end], "\n")
}

func hasContent(nodes []node) bool {
	return firstContentLine(nodes) > 0
}

func firstContentLine(nodes []node) int {
	for _, n := range nodes {
		if strings.TrimSpace(n.raw) != "" {
			return n.line
		}
	}
	return 0
}
