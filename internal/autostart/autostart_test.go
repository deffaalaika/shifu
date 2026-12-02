package autostart

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestPlistContent(t *testing.T) {
	p := plist("/opt/shifu & co/bin/shifu", 4747, "/Users/x/.shifu")
	for _, want := range []string{"<string>dev.shifu.server</string>", "<string>/opt/shifu &amp; co/bin/shifu</string>", "<string>serve</string>", "<string>4747</string>", "<key>SHIFU_HOME</key>", "<key>KeepAlive</key>"} {
		if !strings.Contains(p, want) {
			t.Errorf("plist lacks %q", want)
		}
	}
}

func TestUnitContent(t *testing.T) {
	u := unit("/opt/shifu/bin/shifu", 4800, "/home/x/.shifu")
	if !strings.Contains(u, `ExecStart="/opt/shifu/bin/shifu" serve --port 4800`) || !strings.Contains(u, `Environment="SHIFU_HOME=/home/x/.shifu"`) {
		t.Fatalf("unit = %s", u)
	}
}

func TestEnableDisableUseRunner(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	var calls []string
	run = func(name string, args ...string) error {
		calls = append(calls, name+" "+strings.Join(args, " "))
		return nil
	}
	defer func() { run = execRun }()
	if err := Enable("/bin/shifu", 4747, "/h"); err != nil {
		t.Fatal(err)
	}
	on, _ := Status()
	if !on {
		t.Fatal("Status false after Enable")
	}
	if len(calls) == 0 {
		t.Fatal("no service manager calls")
	}
	if err := Disable(); err != nil {
		t.Fatal(err)
	}
	if on, _ := Status(); on {
		t.Fatal("Status true after Disable")
	}
	entries, _ := os.ReadDir(filepath.Join(home, "Library", "LaunchAgents"))
	_ = entries
}
