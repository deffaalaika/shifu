package course

// StepMoves maps the id of every step of old whose id is different in new to its new id, or
// to "" when the step is gone (unchanged ids are left out). A step is found by its module and
// title, then by its title alone; a step whose title changed in place keeps its id.
func StepMoves(old, new *Project) map[string]string {
	type step struct{ id, module, title string }
	list := func(p *Project) []step {
		var out []step
		for _, m := range p.Modules {
			for _, s := range m.Steps {
				out = append(out, step{s.ID, m.Title, s.Title})
			}
		}
		return out
	}
	olds, news := list(old), list(new)
	match := map[string]string{} // old id -> new id
	taken := map[string]bool{}   // new ids already matched
	keys := []func(step) string{
		func(s step) string { return s.module + "\x00" + s.title },
		func(s step) string { return s.title },
	}
	for _, key := range keys {
		oldCount, newCount := map[string]int{}, map[string]int{}
		for _, s := range olds {
			oldCount[key(s)]++
		}
		for _, s := range news {
			newCount[key(s)]++
		}
		where := map[string]string{}
		for _, s := range news {
			if newCount[key(s)] == 1 && !taken[s.id] {
				where[key(s)] = s.id
			}
		}
		for _, s := range olds {
			if _, done := match[s.id]; done || oldCount[key(s)] != 1 {
				continue
			}
			if id, ok := where[key(s)]; ok && !taken[id] {
				match[s.id], taken[id] = id, true
			}
		}
	}
	exists := map[string]bool{}
	for _, s := range news {
		exists[s.id] = true
	}
	for _, s := range olds { // renamed in place: its position is still free
		if _, done := match[s.id]; !done && exists[s.id] && !taken[s.id] {
			match[s.id], taken[s.id] = s.id, true
		}
	}
	moves := map[string]string{}
	for _, s := range olds {
		if id, ok := match[s.id]; !ok {
			moves[s.id] = ""
		} else if id != s.id {
			moves[s.id] = id
		}
	}
	return moves
}
