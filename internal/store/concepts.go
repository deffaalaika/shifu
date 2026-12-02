package store

import (
	"errors"
	"os"

	"github.com/deffaalaika/shifu/internal/fsx"
	"github.com/deffaalaika/shifu/internal/home"
)

// Concept gathers every explanation and use of one concept across projects.
type Concept struct {
	ID    string       `json:"id"`
	Title string       `json:"title"`
	Defs  []ConceptDef `json:"defs"`
	Uses  []ConceptUse `json:"uses"`
}

// ConceptDef is one project's explanation of a concept.
type ConceptDef struct {
	Project      string `json:"project"`
	ProjectTitle string `json:"projectTitle"`
	HTML         string `json:"html"`
}

// ConceptUse is a step tagged with a concept.
type ConceptUse struct {
	Project      string `json:"project"`
	ProjectTitle string `json:"projectTitle"`
	Step         string `json:"step"`
	StepTitle    string `json:"stepTitle"`
}

// RebuildConcepts regenerates concepts.json from every published project.
func RebuildConcepts() error {
	projects, err := Published()
	if err != nil {
		return err
	}
	reg := map[string]*Concept{}
	get := func(id string) *Concept {
		if c, ok := reg[id]; ok {
			return c
		}
		c := &Concept{ID: id, Title: id, Defs: []ConceptDef{}, Uses: []ConceptUse{}}
		reg[id] = c
		return c
	}
	for _, p := range projects {
		for _, d := range p.Concepts {
			c := get(d.ID)
			c.Title = d.Title
			c.Defs = append(c.Defs, ConceptDef{Project: p.ID, ProjectTitle: p.Title, HTML: d.HTML})
		}
		for _, m := range p.Modules {
			for _, s := range m.Steps {
				for _, id := range s.Concepts {
					c := get(id)
					c.Uses = append(c.Uses, ConceptUse{Project: p.ID, ProjectTitle: p.Title, Step: s.ID, StepTitle: s.Title})
				}
			}
		}
	}
	out := map[string]Concept{}
	for id, c := range reg {
		out[id] = *c
	}
	path, err := home.Path("concepts.json")
	if err != nil {
		return err
	}
	return fsx.WriteJSON(path, out)
}

// LoadConcepts reads concepts.json (empty when missing).
func LoadConcepts() (map[string]Concept, error) {
	path, err := home.Path("concepts.json")
	if err != nil {
		return nil, err
	}
	out := map[string]Concept{}
	if err := fsx.ReadJSON(path, &out); errors.Is(err, os.ErrNotExist) {
		return map[string]Concept{}, nil
	} else if err != nil {
		return nil, err
	}
	return out, nil
}
