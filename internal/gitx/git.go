// Package gitx runs git and parses its output.
package gitx

import (
	"bytes"
	"fmt"
	"os"
	"os/exec"
	"strings"
)

// Run executes git in dir and returns its stdout. The error includes stderr.
func Run(dir string, args ...string) (string, error) {
	full := append([]string{"-c", "core.quotepath=false"}, args...)
	cmd := exec.Command("git", full...)
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), "GIT_TERMINAL_PROMPT=0", "LC_ALL=C")
	var out, errb bytes.Buffer
	cmd.Stdout = &out
	cmd.Stderr = &errb
	if err := cmd.Run(); err != nil {
		return out.String(), fmt.Errorf("git %s: %v: %s", strings.Join(args, " "), err, strings.TrimSpace(errb.String()))
	}
	return out.String(), nil
}

// Change is one file changed between two commits.
type Change struct {
	Status  byte // 'A' added, 'M' modified, 'D' deleted, 'R' renamed
	Path    string
	OldPath string // set for renames
	Binary  bool
}

// Changes lists the files changed between from and to, detecting renames and binary files.
func Changes(dir, from, to string) ([]Change, error) {
	ns, err := Run(dir, "diff", "-z", "-M", "--name-status", from, to)
	if err != nil {
		return nil, err
	}
	num, err := Run(dir, "diff", "-z", "-M", "--numstat", from, to)
	if err != nil {
		return nil, err
	}
	binary := binaryPaths(num)

	var out []Change
	f := strings.Split(strings.TrimSuffix(ns, "\x00"), "\x00")
	for i := 0; i < len(f); i++ {
		if f[i] == "" {
			continue
		}
		st := f[i][0]
		c := Change{}
		switch st {
		case 'R', 'C':
			if i+2 >= len(f) {
				return nil, fmt.Errorf("git diff --name-status: truncated rename entry")
			}
			c.Status, c.OldPath, c.Path = 'R', f[i+1], f[i+2]
			if st == 'C' {
				c.Status, c.OldPath = 'A', ""
			}
			i += 2
		default:
			if i+1 >= len(f) {
				return nil, fmt.Errorf("git diff --name-status: truncated entry")
			}
			c.Status, c.Path = st, f[i+1]
			if st == 'T' {
				c.Status = 'M'
			}
			i++
		}
		c.Binary = binary[c.Path]
		out = append(out, c)
	}
	return out, nil
}

// binaryPaths parses `git diff -z --numstat` and returns the paths reported as binary ("-\t-").
func binaryPaths(num string) map[string]bool {
	res := map[string]bool{}
	f := strings.Split(num, "\x00")
	for i := 0; i < len(f); i++ {
		rec := f[i]
		if rec == "" {
			continue
		}
		parts := strings.SplitN(rec, "\t", 3)
		if len(parts) != 3 {
			continue
		}
		isBin := parts[0] == "-" && parts[1] == "-"
		path := parts[2]
		if path == "" && i+2 < len(f) { // rename: "a\td\t\0old\0new\0"
			path = f[i+2]
			i += 2
		}
		if isBin {
			res[path] = true
		}
	}
	return res
}
