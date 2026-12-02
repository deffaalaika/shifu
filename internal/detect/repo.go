// Package detect inspects the machine and the developer's repositories so the birth
// interview only asks what it cannot find out.
package detect

import (
	"encoding/json"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"

	"github.com/deffaalaika/shifu/internal/gitx"
)

// RepoReport is what shifu learns about a repository without asking.
type RepoReport struct {
	Path           string            `json:"path"`
	Name           string            `json:"name"`
	Root           string            `json:"root"`
	DefaultBranch  string            `json:"defaultBranch"`
	Remote         string            `json:"remote,omitempty"`
	Kinds          []string          `json:"kinds"`
	Playbook       string            `json:"playbook"`
	Modules        []string          `json:"modules,omitempty"`
	Tools          Tools             `json:"tools"`
	Docs           Docs              `json:"docs"`
	CommitStyle    CommitStyle       `json:"commitStyle"`
	BranchPrefixes map[string]int    `json:"branchPrefixes"`
	BuildFiles     []string          `json:"buildFiles"`
	Scripts        map[string]string `json:"scripts,omitempty"`
	LangCounts     map[string]int    `json:"langCounts"`
}

// Tools are libraries and services found in build files.
type Tools struct {
	DI    []string `json:"di"`
	Tests []string `json:"tests"`
	Lint  []string `json:"lint"`
	CI    []string `json:"ci"`
}

// Docs flags instruction files the team keeps in the repo.
type Docs struct {
	Claude       bool `json:"claude"`
	Agents       bool `json:"agents"`
	Contributing bool `json:"contributing"`
	PRTemplate   bool `json:"prTemplate"`
}

// CommitStyle summarizes recent commit subjects.
type CommitStyle struct {
	Kind    string   `json:"kind"` // conventional, ticket, free
	Samples []string `json:"samples"`
}

var (
	conventionalRe = regexp.MustCompile(`^(feat|fix|chore|docs|refactor|test|tests|perf|build|ci|style|revert)(\([^)]*\))?!?: `)
	ticketRe       = regexp.MustCompile(`^\[?[A-Z][A-Z0-9]+-\d+\]?`)
	includeRe      = regexp.MustCompile(`include\s*\(?([^\n]*)`)
	quotedModuleRe = regexp.MustCompile(`["'](:[^"']+)["']`)
)

type keyword struct{ name, needle string }

var (
	diKeys   = []keyword{{"hilt", "hilt"}, {"koin", "koin"}, {"dagger", "com.google.dagger:dagger"}, {"anvil", "anvil"}}
	testKeys = []keyword{{"junit5", "junit-jupiter"}, {"junit5", "org.junit.jupiter"}, {"junit4", "junit:junit"}, {"mockk", "mockk"},
		{"mockito", "mockito"}, {"robolectric", "robolectric"}, {"roborazzi", "roborazzi"}, {"paparazzi", "paparazzi"},
		{"kotest", "kotest"}, {"turbine", "turbine"}, {"espresso", "espresso"}, {"compose-ui-test", "ui-test-junit4"},
		{"truth", "com.google.truth"}, {"jest", `"jest"`}, {"vitest", `"vitest"`}, {"mocha", `"mocha"`},
		{"playwright", "playwright"}, {"cypress", `"cypress"`}, {"pytest", "pytest"}}
	lintKeys = []keyword{{"ktlint", "ktlint"}, {"detekt", "detekt"}, {"spotless", "spotless"}, {"eslint", "eslint"},
		{"prettier", "prettier"}, {"android-lint", "lint {"}, {"swiftlint", "swiftlint"}}
	webDeps     = []string{`"react"`, `"vue"`, `"svelte"`, `"next"`, `"vite"`, `"@angular/core"`, `"nuxt"`}
	backendDeps = []string{`"express"`, `"fastify"`, `"@nestjs/core"`, `"koa"`, `"@hapi/hapi"`}
	jvmBackend  = []string{"org.springframework", "io.ktor", "io.micronaut", "io.quarkus"}
)

var buildFileNames = []string{"local.properties", "keystore.properties", "secrets.properties", "signing.properties",
	".env", ".env.local", "local.env", "google-services.json", "GoogleService-Info.plist"}

// Repo inspects the git repository containing path.
func Repo(path string) (RepoReport, error) {
	abs, err := filepath.Abs(path)
	if err != nil {
		return RepoReport{}, err
	}
	out, err := gitx.Run(abs, "rev-parse", "--show-toplevel")
	if err != nil {
		return RepoReport{}, fmt.Errorf("%s is not inside a git repository", abs)
	}
	root := strings.TrimSpace(out)
	r := RepoReport{Path: abs, Root: root, Name: filepath.Base(root), Kinds: []string{}, BranchPrefixes: map[string]int{},
		BuildFiles: []string{}, LangCounts: map[string]int{}}
	r.DefaultBranch = defaultBranch(root)
	if u, err := gitx.Run(root, "remote", "get-url", "origin"); err == nil {
		r.Remote = stripUserinfo(strings.TrimSpace(u))
	}

	lsOut, _ := gitx.Run(root, "ls-files")
	files := strings.Split(strings.TrimSpace(lsOut), "\n")
	has := map[string]bool{}
	var buildText strings.Builder
	for _, f := range files {
		if f == "" {
			continue
		}
		has[f] = true
		if ext := strings.ToLower(filepath.Ext(f)); ext != "" {
			r.LangCounts[ext]++
		}
		base := filepath.Base(f)
		switch {
		case base == "build.gradle" || base == "build.gradle.kts" || base == "settings.gradle" || base == "settings.gradle.kts" ||
			base == "libs.versions.toml" || base == "package.json" || base == "go.mod" || base == "pyproject.toml" ||
			base == "requirements.txt" || base == "Podfile" || base == "Package.swift" || base == "pubspec.yaml" || base == "pom.xml":
			if strings.Count(f, "/") <= 3 {
				if b, err := os.ReadFile(filepath.Join(root, f)); err == nil && len(b) < 1<<20 {
					buildText.Write(b)
					buildText.WriteByte('\n')
				}
			}
		}
	}
	text := buildText.String()
	lower := strings.ToLower(text)
	contains := func(needles ...string) bool {
		for _, n := range needles {
			if strings.Contains(lower, strings.ToLower(n)) {
				return true
			}
		}
		return false
	}
	anyFile := func(match func(string) bool) bool {
		for f := range has {
			if match(f) {
				return true
			}
		}
		return false
	}
	add := func(k string) { r.Kinds = append(r.Kinds, k) }

	gradle := has["settings.gradle"] || has["settings.gradle.kts"] || has["build.gradle"] || has["build.gradle.kts"] ||
		anyFile(func(f string) bool {
			return strings.HasSuffix(f, "build.gradle.kts") || strings.HasSuffix(f, "build.gradle")
		})
	android := anyFile(func(f string) bool { return strings.HasSuffix(f, "AndroidManifest.xml") }) ||
		contains("com.android.application", "com.android.library")
	if gradle {
		add("gradle")
	}
	if android {
		add("android")
	}
	if contains(`kotlin("multiplatform")`, "org.jetbrains.kotlin.multiplatform", "kotlinmultiplatform", "kotlin-multiplatform") {
		add("kmp")
	}
	if contains("compose = true", "androidx.compose", "compose-bom", "org.jetbrains.compose") {
		add("compose")
	}
	if anyFile(func(f string) bool { return strings.Contains(f, "/res/layout/") && strings.HasSuffix(f, ".xml") }) {
		add("xml-views")
	}
	if r.LangCounts[".kt"] > 0 {
		add("kotlin")
	}
	if r.LangCounts[".java"] > 0 {
		add("java")
	}
	node := has["package.json"]
	web := node && contains(webDeps...)
	nodeBackend := node && contains(backendDeps...)
	if node {
		add("node")
		r.Scripts = packageScripts(filepath.Join(root, "package.json"))
	}
	if web {
		add("web")
	}
	goMod := has["go.mod"]
	if goMod {
		add("go")
	}
	python := has["pyproject.toml"] || has["requirements.txt"]
	if python {
		add("python")
	}
	ios := has["Podfile"] || has["Package.swift"] || anyFile(func(f string) bool { return strings.Contains(f, ".xcodeproj/") })
	if ios {
		add("ios")
	}
	if has["pubspec.yaml"] {
		add("flutter")
	}
	backend := nodeBackend || goMod || python || (gradle && !android && contains(jvmBackend...)) || has["pom.xml"]
	if backend {
		add("backend")
	}
	switch {
	case android:
		r.Playbook = "android"
	case ios:
		r.Playbook = "ios"
	case web:
		r.Playbook = "web"
	case backend:
		r.Playbook = "backend"
	default:
		r.Playbook = "generic"
	}

	r.Modules = gradleModules(root)
	r.Tools = Tools{DI: found(contains, diKeys), Tests: found(contains, testKeys), Lint: found(contains, lintKeys), CI: ci(has)}
	r.Docs = Docs{
		Claude:       has["CLAUDE.md"] || has[".claude/CLAUDE.md"],
		Agents:       has["AGENTS.md"],
		Contributing: has["CONTRIBUTING.md"] || has[".github/CONTRIBUTING.md"],
		PRTemplate: has[".github/pull_request_template.md"] || has[".github/PULL_REQUEST_TEMPLATE.md"] ||
			has["docs/pull_request_template.md"] || has["pull_request_template.md"],
	}
	r.CommitStyle = commitStyle(root)
	r.BranchPrefixes = branchPrefixes(root)
	r.BuildFiles = buildFiles(root)
	return r, nil
}

func defaultBranch(root string) string {
	if out, err := gitx.Run(root, "symbolic-ref", "--short", "refs/remotes/origin/HEAD"); err == nil {
		return strings.TrimPrefix(strings.TrimSpace(out), "origin/")
	}
	for _, b := range []string{"main", "master", "develop"} {
		if _, err := gitx.Run(root, "rev-parse", "--verify", "--quiet", "refs/heads/"+b); err == nil {
			return b
		}
	}
	out, _ := gitx.Run(root, "branch", "--show-current")
	return strings.TrimSpace(out)
}

func stripUserinfo(u string) string {
	scheme, rest, ok := strings.Cut(u, "://")
	if !ok {
		return u
	}
	if at := strings.Index(rest, "@"); at >= 0 && (strings.Index(rest, "/") < 0 || at < strings.Index(rest, "/")) {
		rest = rest[at+1:]
	}
	return scheme + "://" + rest
}

func packageScripts(path string) map[string]string {
	var pkg struct {
		Scripts map[string]string `json:"scripts"`
	}
	b, err := os.ReadFile(path)
	if err != nil || json.Unmarshal(b, &pkg) != nil {
		return nil
	}
	return pkg.Scripts
}

func gradleModules(root string) []string {
	var mods []string
	for _, name := range []string{"settings.gradle.kts", "settings.gradle"} {
		b, err := os.ReadFile(filepath.Join(root, name))
		if err != nil {
			continue
		}
		for _, m := range includeRe.FindAllStringSubmatch(string(b), -1) {
			for _, q := range quotedModuleRe.FindAllStringSubmatch(m[1], -1) {
				mods = append(mods, q[1])
			}
		}
	}
	return mods
}

func found(contains func(...string) bool, keys []keyword) []string {
	out := []string{}
	seen := map[string]bool{}
	for _, k := range keys {
		if !seen[k.name] && contains(k.needle) {
			out = append(out, k.name)
			seen[k.name] = true
		}
	}
	return out
}

func ci(has map[string]bool) []string {
	out := []string{}
	for f := range has {
		if strings.HasPrefix(f, ".github/workflows/") {
			out = append(out, "github-actions")
			break
		}
	}
	for file, name := range map[string]string{".gitlab-ci.yml": "gitlab-ci", "bitrise.yml": "bitrise", "Jenkinsfile": "jenkins",
		".circleci/config.yml": "circleci", "azure-pipelines.yml": "azure-pipelines", "codemagic.yaml": "codemagic"} {
		if has[file] {
			out = append(out, name)
		}
	}
	sort.Strings(out)
	return out
}

func commitStyle(root string) CommitStyle {
	out, err := gitx.Run(root, "log", "-50", "--format=%s")
	cs := CommitStyle{Kind: "free", Samples: []string{}}
	if err != nil {
		return cs
	}
	var subjects []string
	for _, s := range strings.Split(strings.TrimSpace(out), "\n") {
		if s = strings.TrimSpace(s); s != "" {
			subjects = append(subjects, s)
		}
	}
	if len(subjects) == 0 {
		return cs
	}
	conv, ticket := 0, 0
	for _, s := range subjects {
		if conventionalRe.MatchString(s) {
			conv++
		}
		if ticketRe.MatchString(s) {
			ticket++
		}
	}
	switch {
	case conv*10 >= len(subjects)*6:
		cs.Kind = "conventional"
	case ticket*10 >= len(subjects)*6:
		cs.Kind = "ticket"
	}
	if len(subjects) > 10 {
		subjects = subjects[:10]
	}
	cs.Samples = subjects
	return cs
}

func branchPrefixes(root string) map[string]int {
	out, err := gitx.Run(root, "for-each-ref", "--format=%(refname:short)", "refs/heads", "refs/remotes")
	res := map[string]int{}
	if err != nil {
		return res
	}
	for _, b := range strings.Split(strings.TrimSpace(out), "\n") {
		b = strings.TrimPrefix(strings.TrimSpace(b), "origin/")
		if prefix, _, ok := strings.Cut(b, "/"); ok && prefix != "origin" {
			res[prefix]++
		}
	}
	return res
}

// buildFiles finds files the build needs that git does not track (they must be copied into
// a reference clone).
func buildFiles(root string) []string {
	want := map[string]bool{}
	for _, n := range buildFileNames {
		want[n] = true
	}
	var out []string
	_ = filepath.WalkDir(root, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return nil
		}
		rel, _ := filepath.Rel(root, p)
		if d.IsDir() {
			name := d.Name()
			if rel != "." && (strings.HasPrefix(name, ".") || name == "build" || name == "node_modules" || strings.Count(rel, string(filepath.Separator)) >= 3) {
				return filepath.SkipDir
			}
			return nil
		}
		if want[d.Name()] {
			if _, err := gitx.Run(root, "ls-files", "--error-unmatch", rel); err != nil {
				out = append(out, filepath.ToSlash(rel))
			}
		}
		return nil
	})
	sort.Strings(out)
	if out == nil {
		out = []string{}
	}
	return out
}
