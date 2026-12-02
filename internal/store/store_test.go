package store

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/deffaalaika/shifu/internal/course"
	"github.com/deffaalaika/shifu/internal/fsx"
)

func useHome(t *testing.T) string {
	t.Helper()
	d, _ := filepath.EvalSymlinks(t.TempDir())
	t.Setenv("SHIFU_HOME", d)
	return d
}

var day = time.Date(2026, 12, 2, 10, 0, 0, 0, time.UTC)

func TestSlugify(t *testing.T) {
	if got := Slugify("Show an inline error on the LOGIN screen!!"); got != "show-an-inline-error-on-the-login-screen" {
		t.Fatalf("got %q", got)
	}
	if got := Slugify("Ünïcode / ***"); got != "n-code" && got != "project" {
		t.Logf("non-ascii slug: %q", got)
	}
	if got := Slugify("!!!"); got != "project" {
		t.Fatalf("empty slug = %q, want project", got)
	}
	if got := Slugify(strings.Repeat("abc ", 30)); len(got) > 40 || strings.HasSuffix(got, "-") {
		t.Fatalf("long slug = %q", got)
	}
}

func TestNewProjectCollision(t *testing.T) {
	useHome(t)
	id1, dir1, err := NewProject("Hello World", "build", day)
	if err != nil {
		t.Fatal(err)
	}
	id2, _, err := NewProject("Hello World", "build", day)
	if err != nil {
		t.Fatal(err)
	}
	if id1 != "2026-12-02-hello-world" || id2 != "2026-12-02-hello-world-2" {
		t.Fatalf("ids = %q, %q", id1, id2)
	}
	m, err := LoadMeta(id1)
	if err != nil || m.Status != "draft" || m.Mode != "build" || m.Title != "Hello World" {
		t.Fatalf("meta = %+v, %v", m, err)
	}
	if _, err := os.Stat(filepath.Join(dir1, "assets")); err != nil {
		t.Fatalf("assets dir missing: %v", err)
	}
}

func TestProjectDirRejectsBadIDs(t *testing.T) {
	useHome(t)
	for _, id := range []string{"../x", "A", "", "a/b"} {
		if _, err := ProjectDir(id); err == nil {
			t.Errorf("ProjectDir(%q) accepted", id)
		}
	}
}

func TestParseProgressLimits(t *testing.T) {
	if _, err := ParseProgress([]byte(`{"schema":1,"steps":{"m1s1":{"done":true}}}`)); err != nil {
		t.Fatalf("valid progress rejected: %v", err)
	}
	if _, err := ParseProgress([]byte(`{"schema":2}`)); err == nil {
		t.Error("schema 2 accepted")
	}
	big := `{"schema":1,"notes":{"m1s1":"` + strings.Repeat("x", 1<<20) + `"}}`
	if _, err := ParseProgress([]byte(big)); err == nil {
		t.Error(">1 MiB accepted")
	}
}

func publishFake(t *testing.T, id, title string, steps [][]string, concepts []course.PConcept, used map[string][]string) {
	t.Helper()
	dir, err := ProjectDir(id)
	if err != nil {
		t.Fatal(err)
	}
	p := course.Project{Schema: 1, ID: id, Title: title, Mode: "build", Status: "active", Concepts: concepts,
		Repos:    []course.RepoFront{{Name: "app", Base: "main", Branch: "feat/x"}},
		Overview: course.HTMLSection{HTML: "<p>Overview of " + title + "</p>"}}
	for i, ms := range steps {
		m := course.PModule{ID: "m" + itoa(i+1), Index: i + 1, Title: "Module " + itoa(i+1)}
		for j, st := range ms {
			sid := m.ID + "s" + itoa(j+1)
			m.Steps = append(m.Steps, course.PStep{ID: sid, Index: j + 1, Title: st, WhatHTML: "<p>do " + st + "</p>", Concepts: used[sid]})
			p.Total++
		}
		p.Modules = append(p.Modules, m)
	}
	if err := fsx.WriteJSON(filepath.Join(dir, "project.json"), p); err != nil {
		t.Fatal(err)
	}
	if err := SaveMeta(Meta{ID: id, Title: title, Mode: "build", Status: "active", CreatedAt: day.Format(time.RFC3339), PublishedAt: day.Format(time.RFC3339), Repos: p.Repos}); err != nil {
		t.Fatal(err)
	}
}

func itoa(n int) string { return string(rune('0' + n)) }

func TestListCurrentStep(t *testing.T) {
	useHome(t)
	publishFake(t, "2026-12-02-a", "A", [][]string{{"one", "two"}, {"three"}}, nil, nil)
	if err := SaveProgress("2026-12-02-a", Progress{Schema: 1, Steps: map[string]StepState{"m1s1": {Done: true}}}); err != nil {
		t.Fatal(err)
	}
	if _, _, err := NewProject("Draft", "build", day); err != nil {
		t.Fatal(err)
	}
	list, err := List(false)
	if err != nil {
		t.Fatal(err)
	}
	if len(list) != 1 {
		t.Fatalf("published list has %d entries, want 1 (drafts hidden)", len(list))
	}
	s := list[0]
	if s.Done != 1 || s.Total != 3 || s.Current == nil || s.Current.ID != "m1s2" || s.Current.Title != "two" || s.Repo != "app" {
		t.Fatalf("summary = %+v current=%+v", s, s.Current)
	}
	all, _ := List(true)
	if len(all) != 2 {
		t.Fatalf("List(true) = %d entries, want 2", len(all))
	}
}

func TestLoadProgressDefaultsToEmpty(t *testing.T) {
	useHome(t)
	publishFake(t, "2026-12-02-a", "A", [][]string{{"one"}}, nil, nil)
	p, err := LoadProgress("2026-12-02-a")
	if err != nil || p.Schema != 1 || p.Steps == nil || p.Notes == nil {
		t.Fatalf("progress = %+v, %v", p, err)
	}
}

func TestRebuildConcepts(t *testing.T) {
	useHome(t)
	publishFake(t, "2026-12-01-a", "A", [][]string{{"one"}}, []course.PConcept{{ID: "stateflow", Title: "StateFlow", HTML: "<p>hot</p>"}}, map[string][]string{"m1s1": {"stateflow"}})
	publishFake(t, "2026-12-02-b", "B", [][]string{{"x", "y"}}, nil, map[string][]string{"m1s2": {"stateflow"}})
	if err := RebuildConcepts(); err != nil {
		t.Fatal(err)
	}
	cs, err := LoadConcepts()
	if err != nil {
		t.Fatal(err)
	}
	c, ok := cs["stateflow"]
	if !ok || c.Title != "StateFlow" || len(c.Defs) != 1 || len(c.Uses) != 2 {
		t.Fatalf("concept = %+v", c)
	}
	if c.Uses[1].Project != "2026-12-02-b" || c.Uses[1].Step != "m1s2" || c.Uses[1].StepTitle != "y" {
		t.Fatalf("use = %+v", c.Uses[1])
	}
}

func TestRebuildSearch(t *testing.T) {
	useHome(t)
	publishFake(t, "2026-12-01-a", "A", [][]string{{"one", "two"}}, []course.PConcept{{ID: "c", Title: "C", HTML: "<p>x</p>"}}, nil)
	if err := RebuildSearch(); err != nil {
		t.Fatal(err)
	}
	var entries []SearchEntry
	p, _ := filepath.Abs(filepath.Join(os.Getenv("SHIFU_HOME"), "search.json"))
	if err := fsx.ReadJSON(p, &entries); err != nil {
		t.Fatal(err)
	}
	if len(entries) != 4 { // project + 2 steps + 1 concept
		t.Fatalf("entries = %d: %+v", len(entries), entries)
	}
	if entries[1].Text != "do one" {
		t.Fatalf("step text = %q", entries[1].Text)
	}
}

func TestQA(t *testing.T) {
	useHome(t)
	publishFake(t, "2026-12-02-a", "A", [][]string{{"one"}}, nil, nil)
	if err := AppendQA("2026-12-02-a", QA{Step: "m1s1", Q: "why?", AHTML: "<p>because</p>"}); err != nil {
		t.Fatal(err)
	}
	qa, err := LoadQA("2026-12-02-a")
	if err != nil || len(qa) != 1 || qa[0].At == "" {
		t.Fatalf("qa = %+v, %v", qa, err)
	}
}

func TestServerInfoRoundTrip(t *testing.T) {
	useHome(t)
	if info, _ := LoadServerInfo(); info != nil {
		t.Fatalf("expected no server info, got %+v", info)
	}
	if err := SaveServerInfo(ServerInfo{PID: 42, Port: 4747, Version: "dev"}); err != nil {
		t.Fatal(err)
	}
	info, err := LoadServerInfo()
	if err != nil || info.Port != 4747 {
		t.Fatalf("info = %+v, %v", info, err)
	}
	RemoveServerInfo()
	if info, _ := LoadServerInfo(); info != nil {
		t.Fatal("server info not removed")
	}
}
