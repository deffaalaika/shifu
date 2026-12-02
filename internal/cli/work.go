package cli

import (
	"strings"

	"github.com/deffaalaika/shifu/internal/work"
)

func workSubs() map[string]sub {
	return map[string]sub{
		"clone":  {"create an isolated reference clone of a repo", workClone},
		"remove": {"delete a project's reference clones", workRemove},
		"info":   {"where a project's reference clones are, and their base commits", workInfo},
	}
}

func runWork(e *env, args []string) int { return dispatch(e, "work", workSubs(), args) }

func workClone(e *env, args []string) int {
	fs := flags(e, "work clone")
	id := fs.String("id", "", "project id")
	repo := fs.String("repo", "", "repo name as in course.md")
	path := fs.String("path", "", "the developer's repo")
	base := fs.String("base", "", "base branch")
	cp := fs.String("copy", "", "comma-separated untracked files the build needs")
	if !parse(e, fs, args) || !need(e, map[string]string{"id": *id, "repo": *repo, "path": *path, "base": *base}) {
		return 1
	}
	var files []string
	for _, f := range strings.Split(*cp, ",") {
		if f = strings.TrimSpace(f); f != "" {
			files = append(files, f)
		}
	}
	res, err := work.Clone(*id, *repo, *path, *base, files)
	if err != nil {
		return fail(e, "%v", err)
	}
	JSON(e.stdout, res)
	return 0
}

func workRemove(e *env, args []string) int {
	fs := flags(e, "work remove")
	id := fs.String("id", "", "project id")
	if !parse(e, fs, args) || !need(e, map[string]string{"id": *id}) {
		return 1
	}
	if err := work.Remove(*id); err != nil {
		return fail(e, "%v", err)
	}
	JSON(e.stdout, map[string]bool{"ok": true})
	return 0
}

func workInfo(e *env, args []string) int {
	fs := flags(e, "work info")
	id := fs.String("id", "", "project id")
	if !parse(e, fs, args) || !need(e, map[string]string{"id": *id}) {
		return 1
	}
	info, err := work.Info(*id)
	if err != nil {
		return fail(e, "no reference clones recorded for %s (%v)", *id, err)
	}
	JSON(e.stdout, info)
	return 0
}
