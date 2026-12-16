package config

import (
	"os"
	"path/filepath"
	"strings"
)

// ExpandHome turns "~/..." into an absolute path under the user home directory.
func ExpandHome(p string) (string, error) {
	if p == "" {
		return "", nil
	}
	if p == "~" {
		return os.UserHomeDir()
	}
	if strings.HasPrefix(p, "~/") {
		home, err := os.UserHomeDir()
		if err != nil {
			return "", err
		}
		return filepath.Join(home, p[2:]), nil
	}
	return p, nil
}
