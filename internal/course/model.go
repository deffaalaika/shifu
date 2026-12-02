// Package course parses, validates and compiles course.md files: the step-by-step lessons
// Claude writes from a verified reference implementation.
package course

// Course is the parsed form of a course.md file.
type Course struct {
	Front    Front
	Overview Section
	Setup    Section
	Modules  []Module
	PR       *PR
	Practice *Practice
	Concepts []ConceptDef
}

// Front is the YAML frontmatter.
type Front struct {
	Title    string      `yaml:"title" json:"title"`
	Mode     string      `yaml:"mode" json:"mode"` // build or plan
	Language string      `yaml:"language" json:"language"`
	Practice bool        `yaml:"practice" json:"practice"`
	Repos    []RepoFront `yaml:"repos" json:"repos"`
}

// RepoFront names a repository the course works in.
type RepoFront struct {
	Name   string `yaml:"name" json:"name"`
	Base   string `yaml:"base" json:"base"`
	Branch string `yaml:"branch" json:"branch"`
}

// Section is free Markdown with optional screenshots.
type Section struct {
	Markdown string
	Screens  []Screen
	Line     int
}

// Screen is a screenshot stored under the project's assets/ folder.
type Screen struct {
	File    string
	Caption string
}

// Module is one commit's worth of steps.
type Module struct {
	Title    string
	Repo     string
	Goal     string
	Steps    []Step
	Commit   *Commit
	Reviewer []QA
	Line     int
}

// Step is one action the developer takes.
type Step struct {
	Title      string
	What       string
	Why        string
	Verify     string
	Watch      string
	Directives []Directive
	Concepts   []string
	Line       int
}

// Directive is an @-line inside a step: code, generated, delete, file or edit.
type Directive struct {
	Kind   string
	Path   string
	Hunk   int // 1-based hunk for @code path#n; 0 means the whole file
	Blocks []Fence
	Line   int
}

// Fence is a fenced code block captured by @file or @edit.
type Fence struct {
	Lang string
	Body string
}

// Commit closes a module.
type Commit struct {
	Message string
	Push    string // now or later
	WhyHere string
	PushWhy string
	Line    int
}

// QA is a question a reviewer may ask, with its answer.
type QA struct {
	Q string
	A string
}

// PR is the suggested pull request.
type PR struct {
	Title string
	Body  string
}

// Practice holds the optional code-review practice.
type Practice struct {
	Quiz   []Quiz
	Essays []Essay
}

// Quiz is a multiple-choice question.
type Quiz struct {
	Q       string
	Options []Option
	Explain string
	Line    int
}

// Option is one quiz answer.
type Option struct {
	Text    string
	Correct bool
}

// Essay is an open question with key points and a model answer.
type Essay struct {
	Q         string
	KeyPoints []string
	Model     string
	Line      int
}

// ConceptDef defines a concept introduced by the course.
type ConceptDef struct {
	ID    string
	Title string
	Body  string
	Line  int
}

// Issue is a problem found while parsing or validating.
type Issue struct {
	Line int    `json:"line"`
	Code string `json:"code"`
	Msg  string `json:"message"`
}
