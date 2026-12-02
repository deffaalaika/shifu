package profile

import (
	"strings"
	"testing"
)

func TestSampleIsValid(t *testing.T) {
	a, err := Load("../skill/testdata/answers.json")
	if err != nil {
		t.Fatal(err)
	}
	if probs := a.Validate(); len(probs) != 0 {
		t.Fatalf("problems: %v", probs)
	}
	if a.Port() != 4747 || a.Repos[0].Copy[0] != "local.properties" {
		t.Fatalf("parsed = %+v", a)
	}
}

func TestValidateReportsBadValues(t *testing.T) {
	a, _ := Load("../skill/testdata/answers.json")
	a.You.Tone = "loud"
	a.Git.Convention = "custom"
	a.Git.Template = ""
	a.Repos[0].Mode = "yolo"
	a.Repos[0].Path = "relative/path"
	probs := strings.Join(a.Validate(), "\n")
	for _, want := range []string{"you.tone", "git.template", "repos[0].mode", "repos[0].path"} {
		if !strings.Contains(probs, want) {
			t.Errorf("problems lack %q:\n%s", want, probs)
		}
	}
}

func TestPlaybooksFromRolesAndRepos(t *testing.T) {
	a, _ := Load("../skill/testdata/answers.json")
	a.You.Roles = []string{"android", "backend"}
	got := strings.Join(a.Playbooks(), ",")
	if got != "android,backend,generic" {
		t.Fatalf("playbooks = %s", got)
	}
}
