package gitx

import "testing"

func ops(h Hunk) string {
	s := ""
	for _, l := range h.Lines {
		s += string(l.Op)
	}
	return s
}

func TestParseHunksTwoHunks(t *testing.T) {
	diff := "diff --git a/A.kt b/A.kt\nindex 1111111..2222222 100644\n--- a/A.kt\n+++ b/A.kt\n" +
		"@@ -1,3 +1,4 @@\n line1\n+added\n line2\n line3\n" +
		"@@ -10,2 +11,2 @@ fun x()\n-old\n+new\n tail\n"
	hs, err := ParseHunks(diff)
	if err != nil {
		t.Fatal(err)
	}
	if len(hs) != 2 {
		t.Fatalf("got %d hunks, want 2", len(hs))
	}
	h0, h1 := hs[0], hs[1]
	if h0.OldStart != 1 || h0.OldLines != 3 || h0.NewStart != 1 || h0.NewLines != 4 {
		t.Errorf("hunk0 header = %+v", h0)
	}
	if ops(h0) != " + "+" " {
		t.Errorf("hunk0 ops = %q", ops(h0))
	}
	if h0.Lines[1].Text != "added" {
		t.Errorf("hunk0 line1 text = %q", h0.Lines[1].Text)
	}
	if h1.OldStart != 10 || h1.OldLines != 2 || h1.NewStart != 11 || h1.NewLines != 2 {
		t.Errorf("hunk1 header = %+v", h1)
	}
	if ops(h1) != "-+ " {
		t.Errorf("hunk1 ops = %q", ops(h1))
	}
}

func TestParseHunksHeaderWithoutCounts(t *testing.T) {
	hs, err := ParseHunks("@@ -1 +1 @@\n-a\n+b\n")
	if err != nil {
		t.Fatal(err)
	}
	if len(hs) != 1 || hs[0].OldLines != 1 || hs[0].NewLines != 1 {
		t.Fatalf("got %+v", hs)
	}
}

func TestParseHunksSkipsNoNewlineMarker(t *testing.T) {
	hs, err := ParseHunks("@@ -1,1 +1,1 @@\n-a\n\\ No newline at end of file\n+b\n\\ No newline at end of file\n")
	if err != nil {
		t.Fatal(err)
	}
	if got := ops(hs[0]); got != "-+" {
		t.Fatalf("ops = %q, want -+", got)
	}
}

func TestParseHunksEmpty(t *testing.T) {
	hs, err := ParseHunks("")
	if err != nil || len(hs) != 0 {
		t.Fatalf("got %v, %v", hs, err)
	}
}

func TestParseHunksBadHeader(t *testing.T) {
	if _, err := ParseHunks("@@ nonsense @@\n+x\n"); err == nil {
		t.Fatal("expected error for malformed hunk header")
	}
}
