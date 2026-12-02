package detect

import (
	"runtime"
	"slices"
	"testing"

	"github.com/deffaalaika/shifu/internal/testutil"
)

func TestRepoAndroid(t *testing.T) {
	r := testutil.NewRepo(t)
	r.Write("settings.gradle.kts", "rootProject.name = \"demo\"\ninclude(\":app\", \":core\")\n")
	r.Write("app/build.gradle.kts", `plugins {
    id("com.android.application")
    id("com.google.dagger.hilt.android")
    id("io.github.takahirom.roborazzi")
}
android {
    buildFeatures { compose = true }
}
dependencies {
    testImplementation(libs.mockk)
    testImplementation(libs.turbine)
}
`)
	r.Write("gradle/libs.versions.toml", "[libraries]\nmockk = { module = \"io.mockk:mockk\", version = \"1.13\" }\nturbine = { module = \"app.cash.turbine:turbine\", version = \"1.0\" }\n")
	r.Write("app/src/main/AndroidManifest.xml", "<manifest/>\n")
	r.Write("app/src/main/java/demo/Main.kt", "class Main\n")
	r.Write(".gitignore", "local.properties\nbuild/\n")
	r.Write(".github/workflows/ci.yml", "on: push\n")
	r.Write("CLAUDE.md", "# rules\n")
	r.Commit("feat: initial app")
	r.Write("a.txt", "a")
	r.Commit("fix(ui): button color")
	r.Write("b.txt", "b")
	r.Commit("chore: bump deps")
	r.Git("branch", "feature/login")
	r.Write("local.properties", "sdk.dir=/sdk\n")

	rep, err := Repo(r.Dir)
	if err != nil {
		t.Fatal(err)
	}
	for _, k := range []string{"android", "gradle", "compose", "kotlin"} {
		if !slices.Contains(rep.Kinds, k) {
			t.Errorf("kinds %v lack %q", rep.Kinds, k)
		}
	}
	if rep.Playbook != "android" || rep.DefaultBranch != "main" || rep.Name == "" {
		t.Errorf("playbook=%q branch=%q name=%q", rep.Playbook, rep.DefaultBranch, rep.Name)
	}
	if !slices.Equal(rep.Modules, []string{":app", ":core"}) {
		t.Errorf("modules = %v", rep.Modules)
	}
	if !slices.Contains(rep.Tools.DI, "hilt") {
		t.Errorf("DI = %v", rep.Tools.DI)
	}
	for _, k := range []string{"mockk", "turbine", "roborazzi"} {
		if !slices.Contains(rep.Tools.Tests, k) {
			t.Errorf("tests %v lack %q", rep.Tools.Tests, k)
		}
	}
	if !slices.Contains(rep.Tools.CI, "github-actions") {
		t.Errorf("CI = %v", rep.Tools.CI)
	}
	if rep.CommitStyle.Kind != "conventional" || len(rep.CommitStyle.Samples) != 3 {
		t.Errorf("commit style = %+v", rep.CommitStyle)
	}
	if !slices.Contains(rep.BuildFiles, "local.properties") {
		t.Errorf("build files = %v", rep.BuildFiles)
	}
	if !rep.Docs.Claude {
		t.Error("CLAUDE.md not detected")
	}
	if rep.BranchPrefixes["feature"] != 1 {
		t.Errorf("branch prefixes = %v", rep.BranchPrefixes)
	}
}

func TestRepoNodeBackend(t *testing.T) {
	r := testutil.NewRepo(t)
	r.Write("package.json", `{"name":"api","scripts":{"test":"jest","start":"node index.js"},"dependencies":{"express":"^4"},"devDependencies":{"jest":"^29"}}`)
	r.Write("index.js", "require('express')\n")
	r.Commit("Add server")
	r.Write("x.js", "1")
	r.Commit("Fix the bug in routes")
	rep, err := Repo(r.Dir)
	if err != nil {
		t.Fatal(err)
	}
	if rep.Playbook != "backend" || !slices.Contains(rep.Kinds, "node") || rep.Scripts["test"] != "jest" {
		t.Fatalf("report = %+v", rep)
	}
	if rep.CommitStyle.Kind != "free" || !slices.Contains(rep.Tools.Tests, "jest") {
		t.Fatalf("style=%+v tests=%v", rep.CommitStyle, rep.Tools.Tests)
	}
}

func TestRepoRejectsNonGit(t *testing.T) {
	if _, err := Repo(t.TempDir()); err == nil {
		t.Fatal("expected an error for a folder that is not a git repo")
	}
}

func TestStripUserinfo(t *testing.T) {
	cases := map[string]string{
		"https://user:token@github.com/a/b.git": "https://github.com/a/b.git",
		"git@github.com:a/b.git":                "git@github.com:a/b.git",
		"https://github.com/a/b":                "https://github.com/a/b",
	}
	for in, want := range cases {
		if got := stripUserinfo(in); got != want {
			t.Errorf("stripUserinfo(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestEnvBasics(t *testing.T) {
	e := Env()
	if e.OS != runtime.GOOS || e.Arch != runtime.GOARCH || e.Git == "" {
		t.Fatalf("env = %+v", e)
	}
}
