package openx

import (
	"fmt"
	"path/filepath"
	"strings"

	"github.com/ashmanvi/nest/config"
)

// Paths resolves a project name under the host project root and optional local mount.
type Paths struct {
	Host  string // path on the Windows host
	Local string // path under mount_point when set; may be empty
}

// Resolve joins project_root with name. name is a relative project path (no "..").
func Resolve(cfg *config.Config, name string) (Paths, error) {
	name = strings.TrimSpace(name)
	name = strings.ReplaceAll(name, "\\", "/")
	name = strings.Trim(name, "/")
	if name == "" {
		return Paths{}, fmt.Errorf("project name is required")
	}
	for _, part := range strings.Split(name, "/") {
		if part == "" || part == "." || part == ".." {
			return Paths{}, fmt.Errorf("invalid project path %q", name)
		}
	}
	if strings.TrimSpace(cfg.ProjectRoot) == "" {
		return Paths{}, fmt.Errorf("project_root is empty in config")
	}

	root := strings.ReplaceAll(strings.TrimSpace(cfg.ProjectRoot), "\\", "/")
	root = strings.TrimRight(root, "/")
	hostPath := root + "/" + name

	var local string
	if strings.TrimSpace(cfg.MountPoint) != "" {
		mp, err := config.ExpandHome(cfg.MountPoint)
		if err != nil {
			return Paths{}, err
		}
		local = filepath.Join(mp, filepath.FromSlash(name))
	}

	return Paths{Host: hostPath, Local: local}, nil
}
