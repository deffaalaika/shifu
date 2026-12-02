package guard

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func gitInit(t *testing.T, dir string) {
	t.Helper()
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	if out, err := exec.Command("git", "init", "-q", dir).CombinedOutput(); err != nil {
		t.Fatalf("git init: %v %s", err, out)
	}
}

type fixture struct {
	home  string // as given (may be an unresolved /var/... path on macOS)
	repo  string // developer repo, unresolved path
	clone string // reference clone inside home, resolved path
	other string // plain folder, no git
}

func setup(t *testing.T) fixture {
	t.Helper()
	home := t.TempDir()
	repo := filepath.Join(t.TempDir(), "app")
	gitInit(t, repo)
	resolvedHome, _ := filepath.EvalSymlinks(home)
	clone := filepath.Join(resolvedHome, "work", "2026-12-02-x", "app")
	gitInit(t, clone)
	other := t.TempDir()
	return fixture{home: home, repo: repo, clone: clone, other: other}
}

func payload(tool string, input map[string]string, cwd string) []byte {
	b, _ := json.Marshal(map[string]any{"tool_name": tool, "tool_input": input, "cwd": cwd})
	return b
}

func TestGuard(t *testing.T) {
	f := setup(t)
	bash := func(cmd, cwd string) []byte { return payload("Bash", map[string]string{"command": cmd}, cwd) }
	cases := []struct {
		name    string
		payload []byte
		block   bool
	}{
		{"edit in developer repo", payload("Edit", map[string]string{"file_path": filepath.Join(f.repo, "a.kt")}, f.other), true},
		{"write new file in new dir of repo", payload("Write", map[string]string{"file_path": filepath.Join(f.repo, "new", "dir", "b.kt")}, f.other), true},
		{"relative edit from repo cwd", payload("Edit", map[string]string{"file_path": "src/a.kt"}, f.repo), true},
		{"notebook in repo", payload("NotebookEdit", map[string]string{"notebook_path": filepath.Join(f.repo, "n.ipynb")}, f.other), true},
		{"edit in reference clone", payload("Edit", map[string]string{"file_path": filepath.Join(f.clone, "a.kt")}, f.other), false},
		{"write course file in home", payload("Write", map[string]string{"file_path": filepath.Join(f.home, "projects", "x", "course.md")}, f.repo), false},
		{"write outside repos", payload("Write", map[string]string{"file_path": filepath.Join(f.other, "notes.md")}, f.other), false},
		{"read tool", payload("Read", map[string]string{"file_path": filepath.Join(f.repo, "a.kt")}, f.repo), false},
		{"git status in repo", bash("git status --porcelain", f.repo), false},
		{"git log in repo", bash("git log --oneline -5", f.repo), false},
		{"git commit in repo", bash("git commit -m x", f.repo), true},
		{"git commit in clone", bash("git commit -m 'feat: x'", f.clone), false},
		{"git push in clone", bash("git push origin HEAD", f.clone), true},
		{"git push anywhere", bash("git push", f.other), true},
		{"cd into repo then reset", bash("cd "+f.repo+" && git reset --hard", f.other), true},
		{"git -C repo checkout", bash("git -C "+f.repo+" checkout -b x", f.other), true},
		{"git -C clone checkout", bash("git -C "+f.clone+" checkout -b shifu/x", f.other), false},
		{"bash -c add in repo", bash(`bash -c "git add ."`, f.repo), true},
		{"redirect into repo", bash("echo x > "+filepath.Join(f.repo, "a.txt"), f.other), true},
		{"redirect into clone", bash("echo x > "+filepath.Join(f.clone, "a.txt"), f.other), false},
		{"sed -i in repo", bash("sed -i '' 's/a/b/' "+filepath.Join(f.repo, "f.kt"), f.other), true},
		{"rm in repo", bash("rm -rf "+filepath.Join(f.repo, "build"), f.other), true},
		{"gradle format in repo", bash("./gradlew :app:ktlintFormat", f.repo), true},
		{"gradle test in repo", bash("./gradlew :app:testDebugUnitTest", f.repo), false},
		{"gradle format in clone", bash("./gradlew ktlintFormat", f.clone), false},
		{"branch delete in repo", bash("git branch -D old", f.repo), true},
		{"branch list in repo", bash("git branch -a", f.repo), false},
		{"stash list", bash("git stash list", f.repo), false},
		{"bare stash", bash("git stash", f.repo), true},
		{"heredoc into home", bash("cat <<'EOF' > "+filepath.Join(f.home, "projects", "x", "a.md")+"\ngit push origin main\nEOF", f.repo), false},
		{"adb screencap into home", bash("adb exec-out screencap -p > "+filepath.Join(f.home, "projects", "x", "assets", "after.png"), f.repo), false},
		{"subshell commit in repo", bash("(cd "+f.repo+" && git commit -am x)", f.other), true},
		{"env wrapper commit", bash("GIT_AUTHOR_NAME=x git commit -m y", f.repo), true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			reason := Check(tc.payload, f.home)
			if blocked := reason != ""; blocked != tc.block {
				t.Fatalf("blocked=%v (reason %q), want %v", blocked, reason, tc.block)
			}
			if tc.block && !strings.HasPrefix(reason, "shifu:") {
				t.Fatalf("reason %q must start with shifu:", reason)
			}
		})
	}
}

func TestGuardMalformedPayloadAllows(t *testing.T) {
	if r := Check([]byte("{not json"), t.TempDir()); r != "" {
		t.Fatalf("malformed payload blocked: %q", r)
	}
}

func TestSplitCommands(t *testing.T) {
	got := splitCommands(`a && b || c; d | e "x && y" $(f) ` + "`g`")
	want := []string{"a ", " b ", " c", " d ", ` e "x && y" `, "f", " ", "g"}
	var trimmed []string
	for _, s := range got {
		if strings.TrimSpace(s) != "" {
			trimmed = append(trimmed, strings.TrimSpace(s))
		}
	}
	var w []string
	for _, s := range want {
		if strings.TrimSpace(s) != "" {
			w = append(w, strings.TrimSpace(s))
		}
	}
	if strings.Join(trimmed, "|") != strings.Join(w, "|") {
		t.Fatalf("split = %q, want %q", trimmed, w)
	}
}

func TestTokens(t *testing.T) {
	got := tokens(`git commit -m "a b" 'c d' e\ f`)
	want := []string{"git", "commit", "-m", "a b", "c d", "e f"}
	if strings.Join(got, "|") != strings.Join(want, "|") {
		t.Fatalf("tokens = %q", got)
	}
}

func writeMeta(t *testing.T, home, id, mode string) {
	t.Helper()
	dir := filepath.Join(home, "projects", id)
	os.MkdirAll(dir, 0o700)
	os.WriteFile(filepath.Join(dir, "meta.json"), []byte(`{"id":"`+id+`","mode":"`+mode+`"}`), 0o600)
}

func TestGuardEnforcesPlanMode(t *testing.T) {
	home, _ := filepath.EvalSymlinks(t.TempDir())
	writeMeta(t, home, "2026-12-02-plan", "plan")
	writeMeta(t, home, "2026-12-02-build", "build")
	cases := []struct {
		name    string
		payload []byte
		block   bool
	}{
		{"write in a plan-mode clone", payload("Write", map[string]string{"file_path": filepath.Join(home, "work", "2026-12-02-plan", "app", "A.kt")}, "/"), true},
		{"write in a build-mode clone", payload("Write", map[string]string{"file_path": filepath.Join(home, "work", "2026-12-02-build", "app", "A.kt")}, "/"), false},
		{"course file of a plan project", payload("Write", map[string]string{"file_path": filepath.Join(home, "projects", "2026-12-02-plan", "course.md")}, "/"), false},
		{"clone for a plan project", payload("Bash", map[string]string{"command": `"/opt/x/bin/shifu" work clone --id 2026-12-02-plan --repo app --path /p --base main`}, "/"), true},
		{"clone for a build project", payload("Bash", map[string]string{"command": `"/opt/x/bin/shifu" work clone --id 2026-12-02-build --repo app --path /p --base main`}, "/"), false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if blocked := Check(tc.payload, home) != ""; blocked != tc.block {
				t.Fatalf("blocked=%v, want %v", blocked, tc.block)
			}
		})
	}
}

func TestGuardFollowsGitDir(t *testing.T) {
	f := setup(t)
	p := payload("Bash", map[string]string{"command": "git --git-dir=" + filepath.Join(f.repo, ".git") + " --work-tree=" + f.repo + " commit -m x"}, f.other)
	if Check(p, f.home) == "" {
		t.Fatal("commit through --git-dir/--work-tree not blocked")
	}
	p = payload("Bash", map[string]string{"command": "git --git-dir " + filepath.Join(f.repo, ".git") + " reset --hard"}, f.other)
	if Check(p, f.home) == "" {
		t.Fatal("reset through --git-dir not blocked")
	}
}

func TestGuardReviewFindings(t *testing.T) {
	base, _ := filepath.EvalSymlinks(t.TempDir())
	t.Setenv("HOME", base)
	home := filepath.Join(base, ".shifu")
	repo := filepath.Join(base, "app")
	gitInit(t, repo)
	clone := filepath.Join(home, "work", "2026-12-02-x", "app")
	gitInit(t, clone)
	other := t.TempDir()
	bash := func(cmd, cwd string) []byte { return payload("Bash", map[string]string{"command": cmd}, cwd) }
	cases := []struct {
		name    string
		payload []byte
		block   bool
	}{
		{"git show redirected into the repo", bash("git show HEAD:a.kt > "+filepath.Join(repo, "a.kt"), other), true},
		{"git log redirected from the repo", bash("git log origin/main..HEAD > commits.txt", repo), true},
		{"screenshot via $HOME into the shifu home", bash(`adb exec-out screencap -p > "$HOME/.shifu/projects/p/assets/a.png"`, repo), false},
		{"screenshot via ${HOME}", bash(`adb exec-out screencap -p > "${HOME}/.shifu/projects/p/assets/a.png"`, repo), false},
		{"cd $HOME/app then reset", bash("cd $HOME/app && git reset --hard", other), true},
		{"quoted > in grep", bash(`grep -n ">" src/Foo.kt`, repo), false},
		{"quoted >>> in echo", bash(`echo ">>> step"`, repo), false},
		{"git config read", bash("git config user.name", repo), false},
		{"git config write", bash("git config user.name x", repo), true},
		{"git tag sort", bash("git tag --sort=-creatordate", repo), false},
		{"absolute work-tree replaces -C", bash("git -C "+clone+" --work-tree="+repo+" checkout HEAD -- .", other), true},
		{"here-string does not hide the next line", bash("cat <<<\"x\"\ngit commit -m y", repo), true},
		{"gofmt -w in the repo", bash("gofmt -w .", repo), true},
		{"gofmt -l in the repo", bash("gofmt -l .", repo), false},
		{"prettier --write in the repo", bash("npx prettier --write src", repo), true},
		{"perl -pi in the repo", bash("perl -pi -e 's/a/b/' Foo.kt", repo), true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			reason := Check(tc.payload, home)
			if blocked := reason != ""; blocked != tc.block {
				t.Fatalf("blocked=%v (reason %q), want %v", blocked, reason, tc.block)
			}
		})
	}
}

func TestGuardPlanModeFromProfile(t *testing.T) {
	home, _ := filepath.EvalSymlinks(t.TempDir())
	repo := filepath.Join(t.TempDir(), "app")
	gitInit(t, repo)
	repo, _ = filepath.EvalSymlinks(repo)
	os.MkdirAll(filepath.Join(home, "profile"), 0o700)
	os.WriteFile(filepath.Join(home, "profile", "answers.json"), []byte(`{"schema":1,"repos":[{"name":"app","path":"`+repo+`","mode":"plan"}]}`), 0o600)
	writeMeta(t, home, "2026-12-02-b", "build") // created with the wrong --mode
	cases := []struct {
		name    string
		payload []byte
		block   bool
	}{
		{"write in a clone of a plan repo", payload("Write", map[string]string{"file_path": filepath.Join(home, "work", "2026-12-02-b", "app", "A.kt")}, "/"), true},
		{"clone a plan repo by name", payload("Bash", map[string]string{"command": `"/x/bin/shifu" work clone --id 2026-12-02-b --repo app --path /p --base main`}, "/"), true},
		{"clone a plan repo by path", payload("Bash", map[string]string{"command": `"/x/bin/shifu" work clone --id 2026-12-02-b --repo other --path ` + repo + ` --base main`}, "/"), true},
		{"clone another repo", payload("Bash", map[string]string{"command": `"/x/bin/shifu" work clone --id 2026-12-02-b --repo other --path /elsewhere --base main`}, "/"), false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if blocked := Check(tc.payload, home) != ""; blocked != tc.block {
				t.Fatalf("blocked=%v, want %v", blocked, tc.block)
			}
		})
	}
}

func TestGuardPackageManagers(t *testing.T) {
	home, _ := filepath.EvalSymlinks(t.TempDir())
	repo, _ := filepath.EvalSymlinks(t.TempDir())
	gitInit(t, repo)
	cases := map[string]bool{
		"npm install":                    true,
		"npm i left-pad":                 true,
		"npm uninstall left-pad":         true,
		"npm update":                     true,
		"yarn add left-pad":              true,
		"yarn install":                   true,
		"pnpm add left-pad":              true,
		"pnpm install":                   true,
		"npm ci":                         false,
		"npm test":                       false,
		"npm run lint":                   false,
		"yarn install --frozen-lockfile": false,
		"yarn install --immutable":       false,
		"pnpm install --frozen-lockfile": false,
		"yarn test":                      false,
		"pnpm run build":                 false,
	}
	for cmd, block := range cases {
		t.Run(cmd, func(t *testing.T) {
			r := Check(payload("Bash", map[string]string{"command": cmd}, repo), home)
			if (r != "") != block {
				t.Fatalf("blocked=%v (%q), want %v", r != "", r, block)
			}
		})
	}
}
