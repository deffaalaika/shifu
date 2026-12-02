package cli

import (
	"os"
	"path/filepath"
	"runtime"

	"github.com/deffaalaika/shifu/internal/detect"
	"github.com/deffaalaika/shifu/internal/home"
	"github.com/deffaalaika/shifu/internal/server"
)

func detectSubs() map[string]sub {
	return map[string]sub{
		"env":  {"toolchains, Android SDK, devices, Claude Code setup", detectEnv},
		"repo": {"what a repository uses (stack, tests, CI, commit style, build files)", detectRepo},
	}
}

func runDetect(e *env, args []string) int { return dispatch(e, "detect", detectSubs(), args) }

func detectEnv(e *env, _ []string) int {
	JSON(e.stdout, detect.Env())
	return 0
}

func detectRepo(e *env, args []string) int {
	path := "."
	if len(args) > 0 {
		path = args[0]
	}
	r, err := detect.Repo(path)
	if err != nil {
		return fail(e, "%v", err)
	}
	JSON(e.stdout, r)
	return 0
}

func runDoctor(e *env, _ []string) int {
	res := map[string]any{"version": Version, "os": runtime.GOOS, "arch": runtime.GOARCH}
	dir, err := home.Dir()
	res["home"] = dir
	writable := false
	if err == nil {
		probe := filepath.Join(dir, ".doctor")
		if os.WriteFile(probe, []byte("ok"), 0o600) == nil {
			writable = true
			os.Remove(probe)
		}
	}
	res["homeWritable"] = writable
	if exe, err := executable(); err == nil {
		res["binary"] = exe
	}
	res["git"] = detect.Env().Git
	if st, err := server.Status(); err == nil {
		res["website"] = st
	}
	JSON(e.stdout, res)
	if !writable {
		return 1
	}
	return 0
}
