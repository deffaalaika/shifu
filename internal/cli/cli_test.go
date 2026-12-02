package cli

import (
	"bytes"
	"strings"
	"testing"
)

func run(t *testing.T, args ...string) (int, string, string) {
	t.Helper()
	var out, errb bytes.Buffer
	code := Run(args, strings.NewReader(""), &out, &errb)
	return code, out.String(), errb.String()
}

func TestRunVersion(t *testing.T) {
	code, out, _ := run(t, "version")
	if code != 0 {
		t.Fatalf("exit %d", code)
	}
	if strings.TrimSpace(out) != "{\n  \"version\": \"dev\"\n}" {
		t.Fatalf("unexpected output: %q", out)
	}
}

func TestRunUnknown(t *testing.T) {
	code, _, errOut := run(t, "nope")
	if code != 1 {
		t.Fatalf("exit %d, want 1", code)
	}
	if !strings.Contains(errOut, "unknown command") {
		t.Fatalf("stderr %q lacks 'unknown command'", errOut)
	}
}

func TestRunHelp(t *testing.T) {
	code, out, _ := run(t, "help")
	if code != 0 {
		t.Fatalf("exit %d", code)
	}
	for name := range commands() {
		if !strings.Contains(out, name) {
			t.Errorf("help output lacks %q", name)
		}
	}
}

func TestGuardCommand(t *testing.T) {
	t.Setenv("SHIFU_HOME", t.TempDir())
	var out, errb bytes.Buffer
	code := Run([]string{"guard"}, strings.NewReader(`{"tool_name":"Bash","tool_input":{"command":"git push"},"cwd":"/"}`), &out, &errb)
	if code != 2 || !strings.HasPrefix(errb.String(), "shifu:") {
		t.Fatalf("exit %d stderr %q", code, errb.String())
	}
	errb.Reset()
	if code := Run([]string{"guard"}, strings.NewReader("not json"), &out, &errb); code != 0 {
		t.Fatalf("malformed payload exit %d", code)
	}
}

func TestDoctorAndDetect(t *testing.T) {
	t.Setenv("SHIFU_HOME", t.TempDir())
	code, out, errOut := run(t, "doctor")
	if code != 0 || !strings.Contains(out, `"version": "dev"`) || !strings.Contains(out, `"homeWritable": true`) {
		t.Fatalf("doctor exit %d: %s %s", code, out, errOut)
	}
	code, out, _ = run(t, "detect", "repo", t.TempDir())
	if code != 1 {
		t.Fatalf("detect repo on a non-git folder exit %d: %s", code, out)
	}
}
