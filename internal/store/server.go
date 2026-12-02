package store

import (
	"errors"
	"os"

	"github.com/deffaalaika/shifu/internal/fsx"
	"github.com/deffaalaika/shifu/internal/home"
)

// DefaultPort is the website's port when nothing else is configured.
const DefaultPort = 4747

// ServerInfo is server.json, written by `shifu up` for the running website.
type ServerInfo struct {
	PID       int    `json:"pid"`
	Port      int    `json:"port"`
	Version   string `json:"version"`
	StartedAt string `json:"startedAt"`
}

// LoadServerInfo returns nil when no server.json exists.
func LoadServerInfo() (*ServerInfo, error) {
	path, err := home.Path("server.json")
	if err != nil {
		return nil, err
	}
	var s ServerInfo
	if err := fsx.ReadJSON(path, &s); errors.Is(err, os.ErrNotExist) {
		return nil, nil
	} else if err != nil {
		return nil, err
	}
	return &s, nil
}

// SaveServerInfo writes server.json.
func SaveServerInfo(s ServerInfo) error {
	path, err := home.Path("server.json")
	if err != nil {
		return err
	}
	return fsx.WriteJSON(path, s)
}

// RemoveServerInfo deletes server.json.
func RemoveServerInfo() {
	if path, err := home.Path("server.json"); err == nil {
		os.Remove(path)
	}
}
