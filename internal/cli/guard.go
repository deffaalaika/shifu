package cli

import (
	"fmt"
	"io"

	"github.com/deffaalaika/shifu/internal/guard"
	"github.com/deffaalaika/shifu/internal/home"
)

// runGuard is the PreToolUse hook: payload on stdin, exit 2 with the reason to block.
func runGuard(e *env, _ []string) int {
	raw, err := io.ReadAll(io.LimitReader(e.stdin, 4<<20))
	if err != nil {
		return 0
	}
	dir, err := home.Dir()
	if err != nil {
		return 0 // never lock the session because of the hook itself
	}
	if reason := guard.Check(raw, dir); reason != "" {
		fmt.Fprintln(e.stderr, reason)
		return 2
	}
	return 0
}
