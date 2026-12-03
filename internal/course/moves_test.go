package course

import (
	"fmt"
	"reflect"
	"testing"
)

func proj(modules ...[]string) *Project {
	p := &Project{}
	for i, steps := range modules {
		m := PModule{ID: fmt.Sprintf("m%d", i+1), Index: i + 1, Title: "M" + string(rune('A'+i))}
		for j, s := range steps {
			m.Steps = append(m.Steps, PStep{ID: fmt.Sprintf("m%ds%d", i+1, j+1), Index: j + 1, Title: s})
		}
		p.Modules = append(p.Modules, m)
	}
	return p
}

func TestStepMoves(t *testing.T) {
	cases := []struct {
		name     string
		old, new *Project
		want     map[string]string
	}{
		{"a step inserted", proj([]string{"A", "B", "C"}, []string{"D"}), proj([]string{"A", "X", "B", "C"}, []string{"D"}),
			map[string]string{"m1s2": "m1s3", "m1s3": "m1s4"}},
		{"a step renamed in place", proj([]string{"A", "B"}), proj([]string{"A", "B, clearer"}), map[string]string{}},
		{"a step removed", proj([]string{"A", "B", "C"}), proj([]string{"A", "C"}), map[string]string{"m1s2": "", "m1s3": "m1s2"}},
		{"nothing changed", proj([]string{"A", "B"}), proj([]string{"A", "B"}), map[string]string{}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := StepMoves(tc.old, tc.new); !reflect.DeepEqual(got, tc.want) {
				t.Fatalf("got %v, want %v", got, tc.want)
			}
		})
	}
}
