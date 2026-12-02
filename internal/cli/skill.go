package cli

import (
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/deffaalaika/shifu/internal/autostart"
	"github.com/deffaalaika/shifu/internal/claudesettings"
	"github.com/deffaalaika/shifu/internal/home"
	"github.com/deffaalaika/shifu/internal/profile"
	"github.com/deffaalaika/shifu/internal/skill"
)

func answersPath() (string, error) { return home.Path("profile", "answers.json") }

// skillDir is the installed base skill: the binary lives in <skill>/bin/shifu.
func skillDir() (string, error) {
	exe, err := executable()
	if err != nil {
		return "", err
	}
	return filepath.Dir(filepath.Dir(exe)), nil
}

func profileSubs() map[string]sub {
	return map[string]sub{"check": {"validate answers.json", profileCheck}}
}

func runProfile(e *env, args []string) int { return dispatch(e, "profile", profileSubs(), args) }

func profileCheck(e *env, args []string) int {
	fs := flags(e, "profile check")
	def, _ := answersPath()
	file := fs.String("file", def, "answers file")
	if !parse(e, fs, args) {
		return 1
	}
	a, err := profile.Load(*file)
	if err != nil {
		return fail(e, "%v", err)
	}
	if probs := a.Validate(); len(probs) > 0 {
		JSON(e.stdout, map[string]any{"ok": false, "problems": probs})
		return 2
	}
	JSON(e.stdout, map[string]any{"ok": true, "playbooks": a.Playbooks()})
	return 0
}

func skillSubs() map[string]sub {
	return map[string]sub{"render": {"generate the personal /shifu skill from answers.json", skillRender}}
}

func runSkill(e *env, args []string) int { return dispatch(e, "skill", skillSubs(), args) }

func skillRender(e *env, args []string) int {
	fs := flags(e, "skill render")
	h, _ := os.UserHomeDir()
	out := fs.String("out", filepath.Join(h, ".claude", "skills", "shifu"), "personal skill folder")
	defDir, _ := skillDir()
	dir := fs.String("skill-dir", defDir, "installed base skill folder")
	if !parse(e, fs, args) {
		return 1
	}
	path, err := answersPath()
	if err != nil {
		return fail(e, "%v", err)
	}
	a, err := profile.Load(path)
	if err != nil {
		return fail(e, "no answers yet (%v): run /shifu-setup first", err)
	}
	bin, _ := executable()
	dataDir, err := home.Dir()
	if err != nil {
		return fail(e, "%v", err)
	}
	res, err := skill.Render(skill.Options{Answers: a, SkillDir: *dir, OutDir: *out, Bin: bin, Home: dataDir, Version: Version, Now: time.Now()})
	if err != nil {
		return fail(e, "%v", err)
	}
	JSON(e.stdout, res)
	return 0
}

func settingsSubs() map[string]sub {
	return map[string]sub{"add-dir": {"let Claude Code write in a folder without asking every time", settingsAddDir}}
}

func runClaudeSettings(e *env, args []string) int {
	return dispatch(e, "claude-settings", settingsSubs(), args)
}

func settingsAddDir(e *env, args []string) int {
	fs := flags(e, "claude-settings add-dir")
	h, _ := os.UserHomeDir()
	settings := fs.String("settings", filepath.Join(h, ".claude", "settings.json"), "settings file")
	dir, rest := firstPositional(args)
	var flagsOnly []string
	for _, a := range rest {
		if a != "" {
			flagsOnly = append(flagsOnly, a)
		}
	}
	if fs.Parse(flagsOnly) != nil || dir == "" {
		return fail(e, "usage: shifu claude-settings add-dir <dir> [--settings FILE]")
	}
	abs, err := filepath.Abs(dir)
	if err != nil {
		return fail(e, "%v", err)
	}
	changed, err := claudesettings.AddDir(*settings, abs)
	if err != nil {
		return fail(e, "%v", err)
	}
	JSON(e.stdout, map[string]any{"changed": changed, "settings": *settings, "dir": abs})
	return 0
}

// firstPositional splits off the first non-empty argument that is neither a flag nor a
// flag's value (flags here always take a value, as --name value or --name=value).
func firstPositional(args []string) (string, []string) {
	for i := 0; i < len(args); i++ {
		a := args[i]
		if strings.HasPrefix(a, "-") {
			if !strings.Contains(a, "=") {
				i++ // skip the flag's value
			}
			continue
		}
		if a == "" {
			continue
		}
		rest := append(append([]string{}, args[:i]...), args[i+1:]...)
		return a, rest
	}
	return "", args
}

func autostartSubs() map[string]sub {
	return map[string]sub{
		"enable":  {"start the website at login", autostartEnable},
		"disable": {"stop starting the website at login", autostartDisable},
		"status":  {"is the login item installed?", autostartStatus},
	}
}

func runAutostart(e *env, args []string) int { return dispatch(e, "autostart", autostartSubs(), args) }

func autostartEnable(e *env, args []string) int {
	port, ok := portFlag(e, "autostart enable", args)
	if !ok {
		return 1
	}
	bin, err := executable()
	if err != nil {
		return fail(e, "%v", err)
	}
	dir, err := home.Dir()
	if err != nil {
		return fail(e, "%v", err)
	}
	if err := autostart.Enable(bin, port, dir); err != nil {
		return fail(e, "%v", err)
	}
	JSON(e.stdout, map[string]any{"enabled": true, "port": port})
	return 0
}

func autostartDisable(e *env, _ []string) int {
	if err := autostart.Disable(); err != nil {
		return fail(e, "%v", err)
	}
	JSON(e.stdout, map[string]bool{"enabled": false})
	return 0
}

func autostartStatus(e *env, _ []string) int {
	on, err := autostart.Status()
	if err != nil {
		return fail(e, "%v", err)
	}
	JSON(e.stdout, map[string]bool{"enabled": on})
	return 0
}
