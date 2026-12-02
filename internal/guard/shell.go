package guard

import (
	"path/filepath"
	"regexp"
	"strings"
)

var (
	blockedGit = set("commit", "push", "reset", "checkout", "switch", "rebase", "merge", "add", "rm", "mv",
		"restore", "clean", "cherry-pick", "revert", "am", "pull", "commit-tree", "update-ref",
		"filter-branch", "gc", "prune", "bisect", "update-index", "checkout-index", "read-tree",
		"fast-import", "replace")
	// subcommand -> first arguments (or flags) that keep it read-only; anything else changes state
	readOnlyForms = map[string]map[string]bool{
		"stash":     set("list", "show"),
		"tag":       set("-l", "--list", "--contains", "--no-contains", "--points-at", "--merged", "--no-merged", "-n"),
		"worktree":  set("list"),
		"apply":     set("--check", "--stat", "--numstat", "--summary"),
		"config":    set("--get", "--get-all", "--get-regexp", "--list", "-l", "--show-origin"),
		"remote":    set("-v", "--verbose", "show", "get-url"),
		"notes":     set("list", "show"),
		"submodule": set("status", "summary"),
		"reflog":    set("show"),
	}
	branchMutating = set("-d", "-D", "-m", "-M", "-f", "-c", "-C", "--delete", "--move", "--force",
		"--copy", "--set-upstream-to", "-u", "--unset-upstream", "--edit-description")
	branchListing = set("-a", "--all", "-r", "--remotes", "-l", "--list", "--show-current", "-v",
		"-vv", "--verbose", "--contains", "--no-contains", "--merged", "--no-merged",
		"--points-at", "--sort", "--format", "--column", "--no-column")
	gitOptsWithValue = set("-C", "-c", "--git-dir", "--work-tree", "--namespace", "--exec-path")
	wrappers         = set("sudo", "env", "command", "exec", "time", "nohup", "xargs", "nice", "timeout", "xcrun")
	shells           = set("bash", "sh", "zsh", "dash", "ksh")
	writersAllArgs   = set("tee", "rm", "rmdir", "touch", "mkdir", "truncate", "mv", "unlink")
	writersLastArg   = set("cp", "install", "ln", "rsync", "ditto")
	gradleWriteFlags = set("--auto-correct", "-PautoCorrect=true", "--autocorrect")

	assignRe      = regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_]*=`)
	shellCRe      = regexp.MustCompile(`^-[A-Za-z]*c[A-Za-z]*$`)
	redirectRe    = regexp.MustCompile(`^(\d*|&)?>>?(.*)$`)
	gradleWriteRe = regexp.MustCompile(`(Format|Apply)$`)
	heredocRe     = regexp.MustCompile(`<<-?\s*(?:'([A-Za-z_][A-Za-z0-9_]*)'|"([A-Za-z_][A-Za-z0-9_]*)"|([A-Za-z_][A-Za-z0-9_]*))`)
	durationRe    = regexp.MustCompile(`^\d+[smhd]?$`)
)

func set(items ...string) map[string]bool {
	m := make(map[string]bool, len(items))
	for _, s := range items {
		m[s] = true
	}
	return m
}

// splitCommands cuts a command line at shell operators outside quotes. Command
// substitutions ($(...) and backticks, also inside double quotes) and subshells become
// segments of their own.
func splitCommands(cmd string) []string {
	var segs []string
	var cur strings.Builder
	var stack []string
	cut := func() {
		segs = append(segs, cur.String())
		cur.Reset()
	}
	pop := func() { stack = stack[:len(stack)-1] }
	for i := 0; i < len(cmd); i++ {
		c := cmd[i]
		top := ""
		if len(stack) > 0 {
			top = stack[len(stack)-1]
		}
		if top == "'" {
			cur.WriteByte(c)
			if c == '\'' {
				pop()
			}
			continue
		}
		if c == '\\' && i+1 < len(cmd) {
			cur.WriteString(cmd[i : i+2])
			i++
			continue
		}
		if strings.HasPrefix(cmd[i:], "$(") {
			cut()
			stack = append(stack, "$(")
			i++
			continue
		}
		if c == '`' {
			cut()
			if top == "`" {
				pop()
			} else {
				stack = append(stack, "`")
			}
			continue
		}
		if top == `"` {
			cur.WriteByte(c)
			if c == '"' {
				pop()
			}
			continue
		}
		switch {
		case c == '\'' || c == '"':
			stack = append(stack, string(c))
			cur.WriteByte(c)
		case c == '(':
			cut()
			stack = append(stack, "(")
		case c == ')':
			cut()
			if top == "$(" || top == "(" {
				pop()
			}
		case strings.HasPrefix(cmd[i:], "&&") || strings.HasPrefix(cmd[i:], "||"):
			cut()
			i++
		case c == ';' || c == '|' || c == '&' || c == '\n':
			cut()
		default:
			cur.WriteByte(c)
		}
	}
	cut()
	var out []string
	for _, s := range segs {
		if strings.TrimSpace(s) != "" {
			out = append(out, s)
		}
	}
	return out
}

// stripHeredocs drops heredoc bodies: they are data written somewhere, not commands.
func stripHeredocs(cmd string) string {
	lines := strings.Split(cmd, "\n")
	var out []string
	for i := 0; i < len(lines); {
		line := lines[i]
		out = append(out, line)
		i++
		for _, m := range heredocRe.FindAllStringSubmatch(line, -1) {
			delim := m[1] + m[2] + m[3]
			for i < len(lines) && strings.TrimSpace(lines[i]) != delim {
				i++
			}
			i++ // the delimiter line
		}
	}
	return strings.Join(out, "\n")
}

// tokens splits one segment into words like a POSIX shell would (quotes and backslashes).
func tokens(s string) []string {
	var out []string
	var cur strings.Builder
	in := false
	for i := 0; i < len(s); i++ {
		c := s[i]
		switch {
		case c == '\'':
			in = true
			j := strings.IndexByte(s[i+1:], '\'')
			if j < 0 {
				return fallbackTokens(s)
			}
			cur.WriteString(s[i+1 : i+1+j])
			i += j + 1
		case c == '"':
			in = true
			i++
			for ; i < len(s) && s[i] != '"'; i++ {
				if s[i] == '\\' && i+1 < len(s) && strings.IndexByte("\"\\$`", s[i+1]) >= 0 {
					i++
				}
				cur.WriteByte(s[i])
			}
			if i >= len(s) {
				return fallbackTokens(s)
			}
		case c == '\\':
			if i+1 < len(s) {
				cur.WriteByte(s[i+1])
				i++
				in = true
			}
		case c == ' ' || c == '\t' || c == '\n':
			if in {
				out = append(out, cur.String())
				cur.Reset()
				in = false
			}
		default:
			cur.WriteByte(c)
			in = true
		}
	}
	if in {
		out = append(out, cur.String())
	}
	return out
}

func fallbackTokens(s string) []string {
	f := strings.Fields(s)
	for i := range f {
		f[i] = strings.Trim(f[i], `'"`)
	}
	return f
}

func stripWrappers(t []string) []string {
	i := 0
	for i < len(t) {
		w := t[i]
		switch {
		case wrappers[w] || assignRe.MatchString(w):
			i++
			continue
		case i > 0 && wrappers[t[i-1]] && strings.HasPrefix(w, "-"):
			i++ // wrapper option such as `env -i`, `nice -n`
			continue
		case i > 0 && (t[i-1] == "timeout" || t[i-1] == "-n") && durationRe.MatchString(w):
			i++ // `timeout 60`, `nice -n 5`
			continue
		}
		break
	}
	return t[i:]
}

// innerScript returns the script run by `bash -c <script>` or `eval <args>`.
func innerScript(t []string) (string, bool) {
	cmd := stripWrappers(t)
	if len(cmd) == 0 {
		return "", false
	}
	name := filepath.Base(cmd[0])
	if name == "eval" {
		return strings.Join(cmd[1:], " "), true
	}
	if shells[name] {
		for j := 1; j < len(cmd)-1; j++ {
			if shellCRe.MatchString(cmd[j]) {
				return cmd[j+1], true
			}
		}
	}
	return "", false
}

// gitCall returns git's subcommand with its args and the -C directory, if this runs git.
func gitCall(t []string) (sub []string, dir string, ok bool) {
	t = stripWrappers(t)
	if len(t) == 0 || filepath.Base(t[0]) != "git" {
		return nil, "", false
	}
	var workTree, gitDir string
	defer func() {
		// The repo is the work tree when given, else the folder holding the git dir.
		switch {
		case workTree != "":
			dir = filepath.Join(dir, workTree)
		case gitDir != "":
			g := filepath.Join(dir, gitDir)
			if filepath.Base(g) == ".git" {
				g = filepath.Dir(g)
			}
			dir = g
		}
	}()
	i := 1
	for i < len(t) && strings.HasPrefix(t[i], "-") {
		opt := t[i]
		if gitOptsWithValue[opt] && i+1 < len(t) {
			switch opt {
			case "-C":
				dir = filepath.Join(dir, t[i+1])
			case "--work-tree":
				workTree = t[i+1]
			case "--git-dir":
				gitDir = t[i+1]
			}
			i += 2
			continue
		}
		if v, ok := strings.CutPrefix(opt, "--work-tree="); ok {
			workTree = v
		}
		if v, ok := strings.CutPrefix(opt, "--git-dir="); ok {
			gitDir = v
		}
		i++
	}
	if i >= len(t) {
		return nil, dir, false
	}
	return t[i:], dir, true
}

// changesState reports whether a git subcommand changes repository state.
func changesState(sub []string) bool {
	name, args := sub[0], sub[1:]
	if blockedGit[name] {
		return true
	}
	if forms, ok := readOnlyForms[name]; ok {
		if name == "reflog" && (len(args) == 0 || (args[0] != "expire" && args[0] != "delete")) {
			return false
		}
		if len(args) == 0 {
			return name == "stash" // bare `git stash` stashes
		}
		for _, a := range args {
			if forms[strings.SplitN(a, "=", 2)[0]] {
				return false
			}
		}
		return true
	}
	if name == "symbolic-ref" {
		n := 0
		for _, a := range args {
			if !strings.HasPrefix(a, "-") {
				n++
			}
		}
		return n >= 2
	}
	if name == "branch" {
		listing := false
		for _, a := range args {
			flag := strings.SplitN(a, "=", 2)[0]
			if branchMutating[flag] {
				return true
			}
			if branchListing[flag] {
				listing = true
			}
		}
		if !listing {
			for _, a := range args {
				if !strings.HasPrefix(a, "-") {
					return true // `git branch <new>` creates a branch
				}
			}
		}
	}
	return false
}

// writeTargets lists the paths a segment would write to (best effort).
func writeTargets(t []string) []string {
	var targets, rest []string
	for i := 0; i < len(t); i++ {
		if m := redirectRe.FindStringSubmatch(t[i]); m != nil && t[i] != "-" && t[i] != ">-" {
			tgt := m[2]
			if tgt == "" && i+1 < len(t) {
				tgt = t[i+1]
				i++
			}
			if tgt != "" && !strings.HasPrefix(tgt, "&") {
				targets = append(targets, tgt)
			}
			continue
		}
		rest = append(rest, t[i])
	}
	cmd := stripWrappers(rest)
	if len(cmd) == 0 {
		return targets
	}
	name := filepath.Base(cmd[0])
	var args []string
	for _, a := range cmd[1:] {
		if !strings.HasPrefix(a, "-") {
			args = append(args, a)
		}
	}
	switch {
	case writersAllArgs[name]:
		targets = append(targets, args...)
	case writersLastArg[name] && len(args) > 0:
		targets = append(targets, args[len(args)-1])
	case name == "sed" || name == "gsed":
		inPlace, hasE := false, false
		for _, a := range cmd[1:] {
			if strings.HasPrefix(a, "-i") || a == "--in-place" {
				inPlace = true
			}
			if a == "-e" || a == "-f" {
				hasE = true
			}
		}
		if inPlace {
			var files []string
			for _, a := range cmd[1:] {
				if a != "" && !strings.HasPrefix(a, "-") {
					files = append(files, a)
				}
			}
			if !hasE && len(files) > 0 {
				files = files[1:] // the first plain argument is the script
			}
			targets = append(targets, files...)
		}
	case name == "adb" && len(cmd) > 1 && cmd[1] == "pull":
		var pull []string
		for _, a := range cmd[2:] {
			if !strings.HasPrefix(a, "-") {
				pull = append(pull, a)
			}
		}
		if len(pull) >= 2 {
			targets = append(targets, pull[len(pull)-1])
		} else {
			targets = append(targets, ".")
		}
	}
	return targets
}

// gradleWrite returns the Gradle task or flag that would rewrite sources, if any.
func gradleWrite(t []string) string {
	cmd := stripWrappers(t)
	if len(cmd) == 0 {
		return ""
	}
	if n := filepath.Base(cmd[0]); n != "gradlew" && n != "gradle" {
		return ""
	}
	for _, a := range cmd[1:] {
		if gradleWriteFlags[a] {
			return a
		}
		parts := strings.Split(a, ":")
		if !strings.HasPrefix(a, "-") && gradleWriteRe.MatchString(parts[len(parts)-1]) {
			return a
		}
	}
	return ""
}
