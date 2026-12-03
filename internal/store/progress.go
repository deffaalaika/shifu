package store

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/deffaalaika/shifu/internal/fsx"
)

// MaxProgressBytes bounds progress.json (notes included).
const MaxProgressBytes = 1 << 20

// Progress is what the developer did on the website: ticked steps, notes, practice.
type Progress struct {
	Schema    int                   `json:"schema"`
	Steps     map[string]StepState  `json:"steps"`
	Notes     map[string]string     `json:"notes"`
	Quiz      map[string]int        `json:"quiz"`
	Essays    map[string]EssayState `json:"essays"`
	LastStep  string                `json:"lastStep,omitempty"`
	UpdatedAt string                `json:"updatedAt,omitempty"`
}

// StepState is one step's tick.
type StepState struct {
	Done bool   `json:"done"`
	At   string `json:"at,omitempty"`
}

// EssayState is the developer's essay answer and self-rating (got, partly, missed).
type EssayState struct {
	Answer string `json:"answer"`
	Self   string `json:"self,omitempty"`
}

func emptyProgress() Progress {
	return Progress{Schema: 1, Steps: map[string]StepState{}, Notes: map[string]string{},
		Quiz: map[string]int{}, Essays: map[string]EssayState{}}
}

func (p *Progress) fill() {
	if p.Steps == nil {
		p.Steps = map[string]StepState{}
	}
	if p.Notes == nil {
		p.Notes = map[string]string{}
	}
	if p.Quiz == nil {
		p.Quiz = map[string]int{}
	}
	if p.Essays == nil {
		p.Essays = map[string]EssayState{}
	}
}

// ParseProgress validates a progress document sent by the website.
func ParseProgress(raw []byte) (Progress, error) {
	if len(raw) > MaxProgressBytes {
		return Progress{}, fmt.Errorf("progress is larger than %d bytes", MaxProgressBytes)
	}
	var p Progress
	if err := json.Unmarshal(raw, &p); err != nil {
		return Progress{}, fmt.Errorf("progress is not valid JSON: %v", err)
	}
	if p.Schema != 1 {
		return Progress{}, fmt.Errorf("unsupported progress schema %d", p.Schema)
	}
	if len(p.Steps) > 2000 || len(p.Notes) > 2000 || len(p.Quiz) > 2000 || len(p.Essays) > 2000 {
		return Progress{}, errors.New("progress has too many entries")
	}
	p.fill()
	return p, nil
}

func progressPath(id string) (string, error) {
	dir, err := ProjectDir(id)
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "progress.json"), nil
}

// LoadProgress reads progress.json, returning an empty progress when there is none yet.
func LoadProgress(id string) (Progress, error) {
	path, err := progressPath(id)
	if err != nil {
		return Progress{}, err
	}
	var p Progress
	if err := fsx.ReadJSON(path, &p); errors.Is(err, os.ErrNotExist) {
		return emptyProgress(), nil
	} else if err != nil {
		return emptyProgress(), err
	}
	if p.Schema == 0 {
		p.Schema = 1
	}
	p.fill()
	return p, nil
}

// SaveProgress writes progress.json atomically.
func SaveProgress(id string, p Progress) error {
	path, err := progressPath(id)
	if err != nil {
		return err
	}
	p.Schema = 1
	p.fill()
	return fsx.WriteJSON(path, p)
}

// QA is an answer Claude gave about a step, shown under that step on the website.
type QA struct {
	Step  string `json:"step"`
	Q     string `json:"q"`
	AHTML string `json:"aHtml"`
	At    string `json:"at"`
}

// LoadQA reads qa.json (empty when missing).
func LoadQA(id string) ([]QA, error) {
	dir, err := ProjectDir(id)
	if err != nil {
		return nil, err
	}
	var qa []QA
	if err := fsx.ReadJSON(filepath.Join(dir, "qa.json"), &qa); errors.Is(err, os.ErrNotExist) {
		return []QA{}, nil
	} else if err != nil {
		return nil, err
	}
	return qa, nil
}

// AppendQA adds one answer to qa.json.
func AppendQA(id string, qa QA) error {
	list, err := LoadQA(id)
	if err != nil {
		return err
	}
	if qa.At == "" {
		qa.At = time.Now().UTC().Format(time.RFC3339)
	}
	dir, _ := ProjectDir(id)
	return fsx.WriteJSON(filepath.Join(dir, "qa.json"), append(list, qa))
}

// MoveSteps re-keys a project's progress and answers after a recompile moved its steps
// (moves as course.StepMoves gives them). A step that is gone loses its tick; its note and
// answers are kept under "removed:<old id>", where the website does not show them.
func MoveSteps(id string, moves map[string]string) error {
	if len(moves) == 0 {
		return nil
	}
	to := func(old string) (string, bool) {
		n, ok := moves[old]
		if !ok {
			return old, true
		}
		return n, n != ""
	}
	p, err := LoadProgress(id)
	if err != nil {
		return err
	}
	steps, notes := map[string]StepState{}, map[string]string{}
	for k, v := range p.Steps {
		if n, keep := to(k); keep {
			steps[n] = v
		}
	}
	for k, v := range p.Notes {
		if n, keep := to(k); keep {
			notes[n] = v
		} else {
			notes["removed:"+k] = v
		}
	}
	p.Steps, p.Notes = steps, notes
	if n, keep := to(p.LastStep); keep {
		p.LastStep = n
	} else {
		p.LastStep = ""
	}
	if err := SaveProgress(id, p); err != nil {
		return err
	}
	qa, err := LoadQA(id)
	if err != nil || len(qa) == 0 {
		return err
	}
	for i := range qa {
		if n, keep := to(qa[i].Step); keep {
			qa[i].Step = n
		} else {
			qa[i].Step = "removed:" + qa[i].Step
		}
	}
	dir, err := ProjectDir(id)
	if err != nil {
		return err
	}
	return fsx.WriteJSON(filepath.Join(dir, "qa.json"), qa)
}
