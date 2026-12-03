package cli

import (
	"os"
	"os/exec"
	"path/filepath"
	"runtime"

	"github.com/deffaalaika/shifu/internal/server"
	"github.com/deffaalaika/shifu/internal/store"
)

func portFlag(e *env, name string, args []string) (int, bool) {
	fs := flags(e, name)
	def := store.DefaultPort
	if info, err := store.LoadServerInfo(); err == nil && info != nil && info.Port > 0 {
		def = info.Port
	}
	port := fs.Int("port", def, "port on 127.0.0.1")
	if !parse(e, fs, args) {
		return 0, false
	}
	if *port < 1 || *port > 65535 {
		fail(e, "--port must be 1-65535")
		return 0, false
	}
	return *port, true
}

func runServe(e *env, args []string) int {
	fs := flags(e, "serve")
	port := fs.Int("port", store.DefaultPort, "port on 127.0.0.1")
	idle := fs.Duration("idle", server.DefaultIdle, "stop after this long without a visitor (0: never)")
	if !parse(e, fs, args) {
		return 1
	}
	if *port < 1 || *port > 65535 {
		return fail(e, "--port must be 1-65535")
	}
	if *idle < 0 {
		return fail(e, "--idle must not be negative")
	}
	if err := server.Serve(*port, Version, *idle); err != nil {
		return fail(e, "%v", err)
	}
	return 0
}

func executable() (string, error) {
	exe, err := os.Executable()
	if err != nil {
		return "", err
	}
	return filepath.EvalSymlinks(exe)
}

func runUp(e *env, args []string) int {
	port, ok := portFlag(e, "up", args)
	if !ok {
		return 1
	}
	exe, err := executable()
	if err != nil {
		return fail(e, "%v", err)
	}
	u, err := server.Up(port, exe, Version)
	if err != nil {
		return fail(e, "%v", err)
	}
	JSON(e.stdout, map[string]string{"url": u})
	return 0
}

func runDown(e *env, _ []string) int {
	if err := server.Down(); err != nil {
		return fail(e, "%v", err)
	}
	JSON(e.stdout, map[string]bool{"ok": true})
	return 0
}

func runStatus(e *env, _ []string) int {
	st, err := server.Status()
	if err != nil {
		return fail(e, "%v", err)
	}
	JSON(e.stdout, st)
	return 0
}

func runOpen(e *env, args []string) int {
	port, ok := portFlag(e, "open", args)
	if !ok {
		return 1
	}
	exe, err := executable()
	if err != nil {
		return fail(e, "%v", err)
	}
	u, err := server.Up(port, exe, Version)
	if err != nil {
		return fail(e, "%v", err)
	}
	opener := "xdg-open"
	if runtime.GOOS == "darwin" {
		opener = "open"
	}
	_ = exec.Command(opener, u).Start()
	JSON(e.stdout, map[string]string{"url": u})
	return 0
}
