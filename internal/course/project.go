package course

// Project is the compiled course the website renders (project.json, schema 1).
type Project struct {
	Schema    int    `json:"schema"`
	ID        string `json:"id"`
	Title     string `json:"title"`
	Mode      string `json:"mode"`
	Language  string `json:"language"`
	Status    string `json:"status"`
	CreatedAt string `json:"createdAt"`
	// Built is when this project.json was compiled. Pages send it back with a save, so a page
	// loaded before a recompile cannot write progress keyed by the old step ids.
	Built    string           `json:"built,omitempty"`
	Repos    []RepoFront      `json:"repos"`
	Overview HTMLSection      `json:"overview"`
	Setup    HTMLSection      `json:"setup"`
	Modules  []PModule        `json:"modules"`
	PR       *PPR             `json:"pr,omitempty"`
	Practice *PPractice       `json:"practice,omitempty"`
	Concepts []PConcept       `json:"concepts"`
	Files    map[string]PFile `json:"files"`
	Total    int              `json:"total"`
}

// HTMLSection is rendered Markdown with screenshots.
type HTMLSection struct {
	HTML    string    `json:"html"`
	Screens []PScreen `json:"screens,omitempty"`
}

// PScreen is a screenshot; Src is relative to the project folder.
type PScreen struct {
	Src     string `json:"src"`
	Caption string `json:"caption"`
}

// PModule is one commit's worth of steps.
type PModule struct {
	ID       string  `json:"id"`
	Index    int     `json:"index"`
	Title    string  `json:"title"`
	Repo     string  `json:"repo"`
	GoalHTML string  `json:"goalHtml"`
	Steps    []PStep `json:"steps"`
	Commit   PCommit `json:"commit"`
	Reviewer []PQA   `json:"reviewer,omitempty"`
}

// PStep is one step.
type PStep struct {
	ID         string   `json:"id"`
	Index      int      `json:"index"`
	Title      string   `json:"title"`
	WhatHTML   string   `json:"whatHtml"`
	WhyHTML    string   `json:"whyHtml"`
	VerifyHTML string   `json:"verifyHtml,omitempty"`
	WatchHTML  string   `json:"watchHtml,omitempty"`
	Blocks     []Block  `json:"blocks,omitempty"`
	Concepts   []string `json:"concepts,omitempty"`
}

// Block is one piece of code to apply: a whole file, one diff hunk, an edit, a rename,
// a deletion or a generated file.
type Block struct {
	Kind      string `json:"kind"` // file, diff, edit, rename, delete, generated
	Path      string `json:"path"`
	OldPath   string `json:"oldPath,omitempty"`
	Lang      string `json:"lang,omitempty"`
	Rows      []Row  `json:"rows,omitempty"`
	Copy      string `json:"copy,omitempty"`
	CopyOld   string `json:"copyOld,omitempty"`
	StartLine int    `json:"startLine,omitempty"`
	Ambiguous bool   `json:"ambiguous,omitempty"`
	FileRef   string `json:"fileRef,omitempty"`
	Command   string `json:"command,omitempty"`
}

// Row is one rendered diff line. Old/New are 1-based line numbers, 0 when absent.
type Row struct {
	Op   string `json:"op"`
	Old  int    `json:"old,omitempty"`
	New  int    `json:"new,omitempty"`
	HTML string `json:"html"`
}

// PFile is a whole file after the change, for the "whole file" view.
type PFile struct {
	Path  string   `json:"path"`
	Lang  string   `json:"lang"`
	Lines []string `json:"lines"`
	Text  string   `json:"text"`
}

// PCommit closes a module.
type PCommit struct {
	Subject  string   `json:"subject"`
	Body     string   `json:"body,omitempty"`
	WhyHTML  string   `json:"whyHtml"`
	Paths    []string `json:"paths"`
	Commands []string `json:"commands"`
	Push     PPush    `json:"push"`
}

// PPush says whether and how to push after the commit.
type PPush struct {
	When    string `json:"when"`
	WhyHTML string `json:"whyHtml,omitempty"`
	Command string `json:"command,omitempty"`
}

// PQA is a reviewer question.
type PQA struct {
	QHTML string `json:"qHtml"`
	AHTML string `json:"aHtml"`
}

// PPR is the suggested pull request.
type PPR struct {
	Title    string `json:"title"`
	BodyHTML string `json:"bodyHtml"`
	BodyText string `json:"bodyText"`
}

// PPractice is the optional code-review practice.
type PPractice struct {
	Quiz   []PQuiz  `json:"quiz,omitempty"`
	Essays []PEssay `json:"essays,omitempty"`
}

// PQuiz is a multiple-choice question; Answer is the index of the correct option.
type PQuiz struct {
	QHTML       string   `json:"qHtml"`
	Options     []string `json:"options"`
	Answer      int      `json:"answer"`
	ExplainHTML string   `json:"explainHtml"`
}

// PEssay is an open question.
type PEssay struct {
	QHTML     string   `json:"qHtml"`
	KeyPoints []string `json:"keyPoints"`
	ModelHTML string   `json:"modelHtml"`
}

// PConcept is a concept defined by this course.
type PConcept struct {
	ID    string `json:"id"`
	Title string `json:"title"`
	HTML  string `json:"html"`
}
