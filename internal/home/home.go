// Package home locates shifu's data directory.
package home

import (
	"os"
	"path/filepath"
)

// Dir returns the shifu data directory: $SHIFU_HOME when set, else ~/.shifu.
// It is created with mode 0700 when missing, and returned with symlinks resolved
// so callers can compare paths reliably (macOS /tmp -> /private/tmp).
func Dir() (string, error) {
	d := os.Getenv("SHIFU_HOME")
	if d == "" {
		h, err := os.UserHomeDir()
		if err != nil {
			return "", err
		}
		d = filepath.Join(h, ".shifu")
	}
	d, err := filepath.Abs(d)
	if err != nil {
		return "", err
	}
	if err := os.MkdirAll(d, 0o700); err != nil {
		return "", err
	}
	return filepath.EvalSymlinks(d)
}

// Path joins parts under Dir().
func Path(parts ...string) (string, error) {
	d, err := Dir()
	if err != nil {
		return "", err
	}
	return filepath.Join(append([]string{d}, parts...)...), nil
}
