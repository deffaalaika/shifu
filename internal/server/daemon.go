package server

import (
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"net/http"
	"os"
	"os/exec"
	"strconv"
	"syscall"
	"time"

	"github.com/deffaalaika/shifu/internal/home"
	"github.com/deffaalaika/shifu/internal/store"
)

// StatusInfo describes the background website.
type StatusInfo struct {
	Running bool   `json:"running"`
	PID     int    `json:"pid,omitempty"`
	Port    int    `json:"port,omitempty"`
	Version string `json:"version,omitempty"`
	URL     string `json:"url,omitempty"`
}

func url(port int) string { return "http://127.0.0.1:" + strconv.Itoa(port) + "/" }

func healthy(port int) (string, bool) {
	c := http.Client{Timeout: 700 * time.Millisecond}
	resp, err := c.Get(url(port) + "api/health")
	if err != nil {
		return "", false
	}
	defer resp.Body.Close()
	var h struct {
		OK      bool   `json:"ok"`
		Version string `json:"version"`
	}
	if json.NewDecoder(resp.Body).Decode(&h) != nil || !h.OK {
		return "", false
	}
	return h.Version, true
}

func alive(pid int) bool {
	return pid > 0 && syscall.Kill(pid, 0) == nil
}

// Status reports whether the background website is running.
func Status() (StatusInfo, error) {
	info, err := store.LoadServerInfo()
	if err != nil || info == nil {
		return StatusInfo{}, err
	}
	if !alive(info.PID) {
		return StatusInfo{}, nil
	}
	v, ok := healthy(info.Port)
	if !ok {
		return StatusInfo{PID: info.PID, Port: info.Port}, nil
	}
	return StatusInfo{Running: true, PID: info.PID, Port: info.Port, Version: v, URL: url(info.Port)}, nil
}

// Up makes sure the website runs on port (reusing a running one of the same version)
// and returns its URL. exe is the shifu binary to start in the background.
func Up(port int, exe, version string) (string, error) {
	st, err := Status()
	if err != nil {
		return "", err
	}
	if st.Running {
		if st.Version == version {
			return st.URL, nil
		}
		if err := Down(); err != nil {
			return "", err
		}
		port = st.Port
	} else {
		store.RemoveServerInfo()
	}
	if v, ok := healthy(port); ok {
		return "", fmt.Errorf("port %d already serves shifu %s started outside `shifu up`; stop it or choose another --port", port, v)
	}
	l, err := net.Listen("tcp", fmt.Sprintf("127.0.0.1:%d", port))
	if err != nil {
		return "", fmt.Errorf("port %d is in use by another program; choose another with --port", port)
	}
	l.Close()

	logPath, err := home.Path("server.log")
	if err != nil {
		return "", err
	}
	logf, err := os.OpenFile(logPath, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o600)
	if err != nil {
		return "", err
	}
	defer logf.Close()
	cmd := exec.Command(exe, "serve", "--port", strconv.Itoa(port))
	cmd.Stdout, cmd.Stderr = logf, logf
	cmd.SysProcAttr = &syscall.SysProcAttr{Setsid: true}
	if err := cmd.Start(); err != nil {
		return "", err
	}
	pid := cmd.Process.Pid
	go func() { _ = cmd.Wait() }() // reap if it exits while we are still running
	deadline := time.Now().Add(5 * time.Second)
	for time.Now().Before(deadline) {
		if _, ok := healthy(port); ok {
			if info, _ := store.LoadServerInfo(); info == nil { // an older binary does not write it
				_ = store.SaveServerInfo(store.ServerInfo{PID: pid, Port: port, Version: version, StartedAt: time.Now().UTC().Format(time.RFC3339)})
			}
			return url(port), nil
		}
		time.Sleep(100 * time.Millisecond)
	}
	_ = cmd.Process.Kill()
	return "", fmt.Errorf("the website did not start within 5s; see %s", logPath)
}

// Down stops the background website.
func Down() error {
	info, err := store.LoadServerInfo()
	if err != nil {
		return err
	}
	if info == nil {
		return nil
	}
	if alive(info.PID) {
		if err := syscall.Kill(info.PID, syscall.SIGTERM); err != nil && !errors.Is(err, syscall.ESRCH) {
			return err
		}
		for i := 0; i < 30 && alive(info.PID); i++ {
			time.Sleep(100 * time.Millisecond)
		}
	}
	store.RemoveServerInfo()
	return nil
}
