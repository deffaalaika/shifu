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

	"github.com/deffaalaika/shifu/internal/autostart"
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

type health struct {
	OK      bool   `json:"ok"`
	Version string `json:"version"`
	PID     int    `json:"pid"`
}

// probe asks the server on port who it is.
func probe(port int) (health, bool) {
	c := http.Client{Timeout: 700 * time.Millisecond}
	resp, err := c.Get(url(port) + "api/health")
	if err != nil {
		return health{}, false
	}
	defer resp.Body.Close()
	var h health
	if json.NewDecoder(resp.Body).Decode(&h) != nil || !h.OK {
		return health{}, false
	}
	return h, true
}

func healthy(port int) (string, bool) {
	h, ok := probe(port)
	return h.Version, ok
}

// ours reports whether the server recorded in info is really running: its port answers
// and reports the same process id. A stale server.json whose PID was reused by another
// program is never mistaken for ours.
func ours(info *store.ServerInfo) (health, bool) {
	if info == nil || !alive(info.PID) {
		return health{}, false
	}
	h, ok := probe(info.Port)
	return h, ok && (h.PID == 0 || h.PID == info.PID)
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
	h, ok := ours(info)
	if !ok {
		return StatusInfo{}, nil
	}
	return StatusInfo{Running: true, PID: info.PID, Port: info.Port, Version: h.Version, URL: url(info.Port)}, nil
}

// Up makes sure the website runs on port (reusing a running one of the same version)
// and returns its URL. exe is the shifu binary to start in the background.
func Up(port int, exe, version string) (string, error) {
	st, err := Status()
	if err != nil {
		return "", err
	}
	if st.Running {
		if st.Version == version && st.Port == port {
			return st.URL, nil
		}
		if err := Down(); err != nil { // another version, or a new port asked for
			return "", err
		}
		if on, _ := autostart.Status(); on && st.Port == port {
			// launchd keeps the login item alive and restarts it at once, now on the
			// updated binary: use that server rather than race it for the port.
			if u, ok := adopt(port, version, 3*time.Second); ok {
				return u, nil
			}
		}
	} else if info, _ := store.LoadServerInfo(); info != nil {
		removeIfPID(info.PID)
	}
	if u, ok := adopt(port, version, 0); ok {
		return u, nil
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
	if _, ok := ours(info); ok {
		if err := syscall.Kill(info.PID, syscall.SIGTERM); err != nil && !errors.Is(err, syscall.ESRCH) {
			return err
		}
		for i := 0; i < 30; i++ {
			if _, up := probe(info.Port); !up {
				break
			}
			time.Sleep(100 * time.Millisecond)
		}
	}
	removeIfPID(info.PID) // stale or stopped; a server restarted meanwhile keeps its own record
	return nil
}

// removeIfPID deletes server.json only if it still describes process pid.
func removeIfPID(pid int) {
	if info, err := store.LoadServerInfo(); err == nil && info != nil && info.PID == pid {
		store.RemoveServerInfo()
	}
}

// adopt uses a healthy shifu of this version already serving port (a login item, or a
// server whose record was lost), waiting up to wait for one to appear.
func adopt(port int, version string, wait time.Duration) (string, bool) {
	deadline := time.Now().Add(wait)
	for {
		if h, ok := probe(port); ok && h.Version == version {
			if info, _ := store.LoadServerInfo(); h.PID > 0 && (info == nil || info.PID != h.PID) {
				_ = store.SaveServerInfo(store.ServerInfo{PID: h.PID, Port: port, Version: version, StartedAt: time.Now().UTC().Format(time.RFC3339)})
			}
			return url(port), true
		}
		if !time.Now().Before(deadline) {
			return "", false
		}
		time.Sleep(100 * time.Millisecond)
	}
}
