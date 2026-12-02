package welcome

import (
	"path/filepath"
	"testing"
	"time"

	"github.com/deffaalaika/shifu/internal/store"
)

func TestPublish(t *testing.T) {
	home, _ := filepath.EvalSymlinks(t.TempDir())
	t.Setenv("SHIFU_HOME", home)
	now := time.Date(2026, 12, 2, 0, 0, 0, 0, time.UTC)
	id, err := Publish(now)
	if err != nil {
		t.Fatal(err)
	}
	if id != "welcome" {
		t.Fatalf("id = %q", id)
	}
	list, err := store.List(false)
	if err != nil || len(list) != 1 || list[0].ID != "welcome" || list[0].Total != 3 {
		t.Fatalf("list = %+v, %v", list, err)
	}
	if err := store.SaveProgress("welcome", store.Progress{Schema: 1, Steps: map[string]store.StepState{"m1s1": {Done: true}}}); err != nil {
		t.Fatal(err)
	}
	if _, err := Publish(now); err != nil { // republishing keeps progress
		t.Fatal(err)
	}
	p, _ := store.LoadProgress("welcome")
	if !p.Steps["m1s1"].Done {
		t.Fatal("republish lost progress")
	}
}
