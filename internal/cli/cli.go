// Package cli implements the shifu command line. Machine output is JSON on stdout;
// human messages go to stderr. Exit codes: 0 ok, 1 error, 2 validation issues or block.
package cli

import (
	"encoding/json"
	"fmt"
	"io"
	"sort"
)

// Version is set at build time with -ldflags "-X github.com/deffaalaika/shifu/internal/cli.Version=v1.2.3".
var Version = "dev"

type env struct {
	stdin          io.Reader
	stdout, stderr io.Writer
}

type command struct {
	summary string
	run     func(e *env, args []string) int
}

func commands() map[string]command {
	return map[string]command{
		"version":         {"print the shifu version", runVersion},
		"help":            {"list commands", runHelp},
		"project":         {"create, compile and publish courses", runProject},
		"concepts":        {"concepts explained across projects", runConcepts},
		"serve":           {"run the website in the foreground", runServe},
		"up":              {"start the website in the background (reuses a running one)", runUp},
		"down":            {"stop the background website", runDown},
		"status":          {"is the website running?", runStatus},
		"open":            {"start the website and open it in the browser", runOpen},
		"guard":           {"PreToolUse hook: block edits to the developer's repos and pushes", runGuard},
		"detect":          {"inspect the machine or a repository", runDetect},
		"doctor":          {"check that shifu can run here", runDoctor},
		"work":            {"reference clones where Claude builds the task first", runWork},
		"profile":         {"check the birth answers", runProfile},
		"skill":           {"render the personal skill", runSkill},
		"claude-settings": {"adjust Claude Code settings for shifu", runClaudeSettings},
		"autostart":       {"run the website at login", runAutostart},
	}
}

// subcommands lists the commands that take a subcommand, for help and for checking the docs.
func subcommands() map[string]map[string]sub {
	return map[string]map[string]sub{
		"project":         projectSubs(),
		"concepts":        conceptsSubs(),
		"detect":          detectSubs(),
		"work":            workSubs(),
		"profile":         profileSubs(),
		"skill":           skillSubs(),
		"claude-settings": settingsSubs(),
		"autostart":       autostartSubs(),
	}
}

// Run executes the command line args (without the program name) and returns the exit code.
func Run(args []string, stdin io.Reader, stdout, stderr io.Writer) int {
	e := &env{stdin: stdin, stdout: stdout, stderr: stderr}
	if len(args) == 0 {
		runHelp(e, nil)
		return 1
	}
	cmd, ok := commands()[args[0]]
	if !ok {
		fmt.Fprintf(stderr, "shifu: unknown command %q (run 'shifu help')\n", args[0])
		return 1
	}
	return cmd.run(e, args[1:])
}

// JSON writes v as indented JSON followed by a newline.
func JSON(w io.Writer, v any) {
	enc := json.NewEncoder(w)
	enc.SetIndent("", "  ")
	enc.SetEscapeHTML(false)
	_ = enc.Encode(v)
}

func runVersion(e *env, _ []string) int {
	JSON(e.stdout, map[string]string{"version": Version})
	return 0
}

func runHelp(e *env, _ []string) int {
	cmds := commands()
	names := make([]string, 0, len(cmds))
	for n := range cmds {
		names = append(names, n)
	}
	sort.Strings(names)
	fmt.Fprintln(e.stdout, "usage: shifu <command> [args]")
	fmt.Fprintln(e.stdout)
	for _, n := range names {
		fmt.Fprintf(e.stdout, "  %-16s %s\n", n, cmds[n].summary)
	}
	return 0
}

// fail prints a message to stderr and returns exit code 1.
func fail(e *env, format string, a ...any) int {
	fmt.Fprintf(e.stderr, "shifu: "+format+"\n", a...)
	return 1
}
