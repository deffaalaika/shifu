package reference

import (
	"fmt"
	"path/filepath"
	"strings"
	"testing"

	"github.com/deffaalaika/shifu/internal/testutil"
)

func numbered(prefix string, n int) []string {
	out := make([]string, n)
	for i := range out {
		out[i] = fmt.Sprintf("%s%02d", prefix, i+1)
	}
	return out
}

func fileByPath(t *testing.T, c Commit, path string) File {
	t.Helper()
	for _, f := range c.Files {
		if f.Path == path {
			return f
		}
	}
	t.Fatalf("commit %q has no file %q", c.Subject, path)
	return File{}
}

func TestExtract(t *testing.T) {
	r := testutil.NewRepo(t)
	r.Write("B.txt", "bye\n")
	cLines := numbered("c", 10)
	r.Write("C.kt", testutil.Lines(cLines...))
	base := r.Commit("base")

	aV1 := numbered("line", 20)
	r.Write("A.kt", testutil.Lines(aV1...))
	r.Commit("c1 add A\n\nbody of c1")

	aV2 := append([]string(nil), aV1...)
	aV2[1] = "changed-top"
	aV2[17] = "changed-bottom"
	r.Write("A.kt", testutil.Lines(aV2...))
	r.Git("rm", "-q", "B.txt")
	r.Git("mv", "C.kt", "D.kt")
	cLines[4] = "c05-edited"
	r.Write("D.kt", testutil.Lines(cLines...))
	r.Write("img.png", "\x89PNG\r\n\x1a\n\x00\x00binary")
	head := r.Commit("c2 edit, delete, rename, binary")

	repo, err := Extract(r.Dir, base, head)
	if err != nil {
		t.Fatal(err)
	}
	if repo.Base != base {
		t.Errorf("Base = %s, want %s", repo.Base, base)
	}
	if len(repo.Commits) != 2 {
		t.Fatalf("got %d commits, want 2", len(repo.Commits))
	}
	c1, c2 := repo.Commits[0], repo.Commits[1]
	if c1.Subject != "c1 add A" || c1.Body != "body of c1" {
		t.Errorf("c1 subject/body = %q / %q", c1.Subject, c1.Body)
	}
	a1 := fileByPath(t, c1, "A.kt")
	if a1.Status != "added" || a1.Lang != "kotlin" || a1.New != testutil.Lines(aV1...) || len(a1.Hunks) != 0 {
		t.Errorf("c1 A.kt = %+v", a1)
	}

	a2 := fileByPath(t, c2, "A.kt")
	if a2.Status != "modified" || len(a2.Hunks) != 2 {
		t.Errorf("c2 A.kt status=%s hunks=%d, want modified/2", a2.Status, len(a2.Hunks))
	}
	if a2.Old != testutil.Lines(aV1...) || a2.New != testutil.Lines(aV2...) {
		t.Error("c2 A.kt Old/New content mismatch")
	}
	b := fileByPath(t, c2, "B.txt")
	if b.Status != "deleted" || b.Old != "bye\n" || b.New != "" {
		t.Errorf("c2 B.txt = %+v", b)
	}
	d := fileByPath(t, c2, "D.kt")
	if d.Status != "renamed" || d.OldPath != "C.kt" || len(d.Hunks) != 1 {
		t.Errorf("c2 D.kt = status %s old %s hunks %d", d.Status, d.OldPath, len(d.Hunks))
	}
	img := fileByPath(t, c2, "img.png")
	if img.Status != "added" || !img.Binary || img.New != "" {
		t.Errorf("c2 img.png = %+v", img)
	}
}

// findBlock is the text a developer searches for: context and removed lines, in order.
func findBlock(h []string) string { return strings.Join(h, "\n") }

func TestExtractWidensAmbiguousContext(t *testing.T) {
	r := testutil.NewRepo(t)
	content := []string{"start", "x", "x", "x", "TARGET", "x", "x", "x", "middle", "x", "x", "x", "TARGET", "x", "x", "x", "end"}
	r.Write("R.kt", testutil.Lines(content...))
	base := r.Commit("base")
	changed := append([]string(nil), content...)
	changed[12] = "CHANGED"
	r.Write("R.kt", testutil.Lines(changed...))
	head := r.Commit("edit second target")

	repo, err := Extract(r.Dir, base, head)
	if err != nil {
		t.Fatal(err)
	}
	f := repo.Commits[0].Files[0]
	if len(f.Ambiguous) != 0 {
		t.Fatalf("Ambiguous = %v, want none", f.Ambiguous)
	}
	var find []string
	for _, l := range f.Hunks[0].Lines {
		if l.Op != '+' {
			find = append(find, l.Text)
		}
	}
	oldText := strings.TrimSuffix(f.Old, "\n")
	if n := strings.Count(oldText, findBlock(find)); n != 1 {
		t.Fatalf("find block occurs %d times in old file, want 1:\n%s", n, findBlock(find))
	}
}

func TestExtractFlagsUnresolvableAmbiguity(t *testing.T) {
	r := testutil.NewRepo(t)
	same := make([]string, 40)
	for i := range same {
		same[i] = "x"
	}
	r.Write("S.kt", testutil.Lines(same...))
	base := r.Commit("base")
	same[19] = "y"
	r.Write("S.kt", testutil.Lines(same...))
	head := r.Commit("edit")

	repo, err := Extract(r.Dir, base, head)
	if err != nil {
		t.Fatal(err)
	}
	if got := repo.Commits[0].Files[0].Ambiguous; len(got) != 1 || got[0] != 0 {
		t.Fatalf("Ambiguous = %v, want [0]", got)
	}
}

func TestExtractRejectsMerge(t *testing.T) {
	r := testutil.NewRepo(t)
	r.Write("a.txt", "a\n")
	base := r.Commit("base")
	r.Git("checkout", "-q", "-b", "side")
	r.Write("b.txt", "b\n")
	r.Commit("side")
	r.Git("checkout", "-q", "main")
	r.Write("c.txt", "c\n")
	r.Commit("main")
	r.Git("merge", "-q", "--no-ff", "-m", "merge", "side")
	head := r.Git("rev-parse", "HEAD")

	_, err := Extract(r.Dir, base, head)
	if err == nil || !strings.Contains(err.Error(), "merge commit") {
		t.Fatalf("err = %v, want merge commit error", err)
	}
}

func TestSaveLoadRoundTrip(t *testing.T) {
	ref := &Reference{Schema: 1, Repos: map[string]Repo{"app": {Base: "abc", Commits: []Commit{{SHA: "def", Subject: "s"}}}}}
	p := filepath.Join(t.TempDir(), "reference.json")
	if err := ref.Save(p); err != nil {
		t.Fatal(err)
	}
	got, err := Load(p)
	if err != nil {
		t.Fatal(err)
	}
	if got.Repos["app"].Commits[0].SHA != "def" {
		t.Fatalf("round trip lost data: %+v", got)
	}
}

func TestLangFor(t *testing.T) {
	cases := map[string]string{"a/B.kt": "kotlin", "build.gradle.kts": "kotlin", "X.java": "java", "res/x.xml": "xml", "build.gradle": "groovy", "libs.versions.toml": "toml", "a.ts": "typescript", "Makefile": "text"}
	for in, want := range cases {
		if got := LangFor(in); got != want {
			t.Errorf("LangFor(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestExtractStripsAIAttribution(t *testing.T) {
	r := testutil.NewRepo(t)
	r.Write("a.txt", "a\n")
	base := r.Commit("base")
	r.Write("a.txt", "b\n")
	r.Commit("fix: change a\n\nWhy it matters.\n\nCo-Authored-By: Jane Doe <jane@example.com>\nCo-Authored-By: Claude Opus 5.5 <noreply@anthropic.com>\nClaude-Session: https://claude.ai/code/session_x\n🤖 Generated with [Claude Code](https://claude.com/claude-code)")
	repo, err := Extract(r.Dir, base, "HEAD")
	if err != nil {
		t.Fatal(err)
	}
	body := repo.Commits[0].Body
	if strings.Contains(body, "Claude") || strings.Contains(body, "anthropic") || strings.Contains(body, "Generated with") {
		t.Fatalf("AI attribution kept: %q", body)
	}
	if !strings.Contains(body, "Why it matters.") || !strings.Contains(body, "Jane Doe") {
		t.Fatalf("human content lost: %q", body)
	}
}
