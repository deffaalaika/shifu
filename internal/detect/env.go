package detect

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"time"
)

// EnvReport describes the developer's machine.
type EnvReport struct {
	OS          string   `json:"os"`
	Arch        string   `json:"arch"`
	Shell       string   `json:"shell"`
	Git         string   `json:"git"`
	Java        string   `json:"java,omitempty"`
	AndroidSDK  string   `json:"androidSdk,omitempty"`
	Emulator    string   `json:"emulator,omitempty"`
	AVDs        []string `json:"avds"`
	ADB         string   `json:"adb,omitempty"`
	Devices     []string `json:"devices"`
	Xcode       string   `json:"xcode,omitempty"`
	Node        string   `json:"node,omitempty"`
	Go          string   `json:"go,omitempty"`
	Python      string   `json:"python,omitempty"`
	Docker      string   `json:"docker,omitempty"`
	Flutter     string   `json:"flutter,omitempty"`
	ClaudeMD    bool     `json:"claudeMd"`
	SkillsFound []string `json:"skills"`
}

func run(timeout time.Duration, name string, args ...string) string {
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()
	out, err := exec.CommandContext(ctx, name, args...).CombinedOutput()
	if err != nil && len(out) == 0 {
		return ""
	}
	return strings.TrimSpace(string(out))
}

func firstLine(s string) string {
	line, _, _ := strings.Cut(s, "\n")
	return strings.TrimSpace(line)
}

func which(name string) string {
	p, err := exec.LookPath(name)
	if err != nil {
		return ""
	}
	return p
}

// Env inspects the machine: toolchains, Android SDK, devices, Claude Code setup.
func Env() EnvReport {
	t := 3 * time.Second
	e := EnvReport{OS: runtime.GOOS, Arch: runtime.GOARCH, Shell: filepath.Base(os.Getenv("SHELL")), AVDs: []string{}, Devices: []string{}, SkillsFound: []string{}}
	e.Git = firstLine(run(t, "git", "--version"))
	if which("java") != "" {
		e.Java = firstLine(run(t, "java", "-version"))
	}
	e.AndroidSDK = androidSDK()
	if e.AndroidSDK != "" {
		if p := filepath.Join(e.AndroidSDK, "emulator", "emulator"); fileExists(p) {
			e.Emulator = p
			for _, l := range strings.Split(run(t, p, "-list-avds"), "\n") {
				if l = strings.TrimSpace(l); l != "" && !strings.Contains(l, " ") {
					e.AVDs = append(e.AVDs, l)
				}
			}
		}
		if p := filepath.Join(e.AndroidSDK, "platform-tools", "adb"); fileExists(p) {
			e.ADB = p
		}
	}
	if e.ADB == "" {
		e.ADB = which("adb")
	}
	if e.ADB != "" {
		for _, l := range strings.Split(run(t, e.ADB, "devices"), "\n")[1:] {
			if f := strings.Fields(l); len(f) == 2 && f[1] == "device" {
				e.Devices = append(e.Devices, f[0])
			}
		}
	}
	if runtime.GOOS == "darwin" && which("xcodebuild") != "" {
		e.Xcode = firstLine(run(t, "xcodebuild", "-version"))
	}
	for name, dst := range map[string]*string{"node": &e.Node, "go": &e.Go, "python3": &e.Python, "docker": &e.Docker, "flutter": &e.Flutter} {
		if which(name) == "" {
			continue
		}
		arg := "--version"
		if name == "go" {
			arg = "version"
		}
		*dst = firstLine(run(t, name, arg))
	}
	if h, err := os.UserHomeDir(); err == nil {
		e.ClaudeMD = fileExists(filepath.Join(h, ".claude", "CLAUDE.md"))
		if entries, err := os.ReadDir(filepath.Join(h, ".claude", "skills")); err == nil {
			for _, d := range entries {
				if d.IsDir() && fileExists(filepath.Join(h, ".claude", "skills", d.Name(), "SKILL.md")) {
					e.SkillsFound = append(e.SkillsFound, d.Name())
				}
			}
		}
	}
	return e
}

func androidSDK() string {
	for _, env := range []string{"ANDROID_HOME", "ANDROID_SDK_ROOT"} {
		if v := os.Getenv(env); v != "" && fileExists(v) {
			return v
		}
	}
	h, err := os.UserHomeDir()
	if err != nil {
		return ""
	}
	for _, p := range []string{filepath.Join(h, "Library", "Android", "sdk"), filepath.Join(h, "Android", "Sdk")} {
		if fileExists(p) {
			return p
		}
	}
	return ""
}

func fileExists(p string) bool {
	_, err := os.Stat(p)
	return err == nil
}
