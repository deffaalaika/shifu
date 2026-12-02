// Package autostart keeps the website running from login: a launchd agent on macOS, a
// systemd user unit on Linux.
package autostart

import (
	"errors"
	"fmt"
	"html"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
)

const label = "dev.shifu.server"

// run executes a service-manager command; tests replace it.
var run = execRun

func execRun(name string, args ...string) error {
	out, err := exec.Command(name, args...).CombinedOutput()
	if err != nil {
		return fmt.Errorf("%s: %v: %s", name, err, out)
	}
	return nil
}

func plist(bin string, port int, shifuHome string) string {
	x := html.EscapeString
	return `<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd">
<plist version="1.0">
<dict>
  <key>Label</key><string>` + label + `</string>
  <key>ProgramArguments</key>
  <array><string>` + x(bin) + `</string><string>serve</string><string>--port</string><string>` + strconv.Itoa(port) + `</string></array>
  <key>EnvironmentVariables</key>
  <dict><key>SHIFU_HOME</key><string>` + x(shifuHome) + `</string></dict>
  <key>RunAtLoad</key><true/>
  <key>KeepAlive</key><true/>
  <key>StandardOutPath</key><string>` + x(filepath.Join(shifuHome, "server.log")) + `</string>
  <key>StandardErrorPath</key><string>` + x(filepath.Join(shifuHome, "server.log")) + `</string>
</dict>
</plist>
`
}

func unit(bin string, port int, shifuHome string) string {
	return fmt.Sprintf(`[Unit]
Description=shifu course website

[Service]
Environment="SHIFU_HOME=%s"
ExecStart="%s" serve --port %d
Restart=on-failure

[Install]
WantedBy=default.target
`, shifuHome, bin, port)
}

func paths() (file string, err error) {
	h, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	if runtime.GOOS == "darwin" {
		return filepath.Join(h, "Library", "LaunchAgents", label+".plist"), nil
	}
	return filepath.Join(h, ".config", "systemd", "user", "shifu.service"), nil
}

// Enable installs and starts the login item for `bin serve --port port`.
func Enable(bin string, port int, shifuHome string) error {
	file, err := paths()
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(file), 0o755); err != nil {
		return err
	}
	if runtime.GOOS == "darwin" {
		if err := os.WriteFile(file, []byte(plist(bin, port, shifuHome)), 0o644); err != nil {
			return err
		}
		domain := "gui/" + strconv.Itoa(os.Getuid())
		_ = run("launchctl", "bootout", domain+"/"+label) // restart if it was loaded
		return run("launchctl", "bootstrap", domain, file)
	}
	if err := os.WriteFile(file, []byte(unit(bin, port, shifuHome)), 0o644); err != nil {
		return err
	}
	if err := run("systemctl", "--user", "daemon-reload"); err != nil {
		return err
	}
	return run("systemctl", "--user", "enable", "--now", "shifu.service")
}

// Disable stops and removes the login item.
func Disable() error {
	file, err := paths()
	if err != nil {
		return err
	}
	if runtime.GOOS == "darwin" {
		_ = run("launchctl", "bootout", "gui/"+strconv.Itoa(os.Getuid())+"/"+label)
	} else {
		_ = run("systemctl", "--user", "disable", "--now", "shifu.service")
	}
	if err := os.Remove(file); err != nil && !errors.Is(err, os.ErrNotExist) {
		return err
	}
	return nil
}

// Status reports whether the login item is installed.
func Status() (bool, error) {
	file, err := paths()
	if err != nil {
		return false, err
	}
	_, err = os.Stat(file)
	if errors.Is(err, os.ErrNotExist) {
		return false, nil
	}
	return err == nil, err
}
