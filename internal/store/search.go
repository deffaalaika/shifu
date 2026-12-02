package store

import (
	"html"
	"regexp"
	"strings"

	"github.com/deffaalaika/shifu/internal/fsx"
	"github.com/deffaalaika/shifu/internal/home"
)

// SearchEntry is one searchable item on the website.
type SearchEntry struct {
	Kind    string `json:"kind"` // project, step, concept
	Project string `json:"project"`
	Step    string `json:"step,omitempty"`
	Title   string `json:"title"`
	Text    string `json:"text"`
}

var (
	tagRe   = regexp.MustCompile(`<[^>]*>`)
	spaceRe = regexp.MustCompile(`\s+`)
)

// PlainText strips tags from HTML and shortens the result to max runes.
func PlainText(h string, max int) string {
	s := strings.TrimSpace(spaceRe.ReplaceAllString(html.UnescapeString(tagRe.ReplaceAllString(h, " ")), " "))
	if r := []rune(s); len(r) > max {
		s = string(r[:max]) + "…"
	}
	return s
}

// RebuildSearch regenerates search.json from every published project.
func RebuildSearch() error {
	projects, err := Published()
	if err != nil {
		return err
	}
	entries := []SearchEntry{}
	for _, p := range projects {
		entries = append(entries, SearchEntry{Kind: "project", Project: p.ID, Title: p.Title, Text: PlainText(p.Overview.HTML, 400)})
		for _, m := range p.Modules {
			for _, s := range m.Steps {
				entries = append(entries, SearchEntry{Kind: "step", Project: p.ID, Step: s.ID, Title: s.Title,
					Text: PlainText(s.WhatHTML+" "+s.WhyHTML, 400)})
			}
		}
		for _, c := range p.Concepts {
			entries = append(entries, SearchEntry{Kind: "concept", Project: p.ID, Step: c.ID, Title: c.Title, Text: PlainText(c.HTML, 400)})
		}
	}
	path, err := home.Path("search.json")
	if err != nil {
		return err
	}
	return fsx.WriteJSON(path, entries)
}
