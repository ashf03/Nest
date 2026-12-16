package config

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
)

// Config is the client-side Nest settings file.
type Config struct {
	Host          string
	User          string
	Port          int
	IdentityFile  string
	Share         string
	MountPoint    string
	ProjectRoot   string
	MoonlightApp  string
	MoonlightHost string
}

const defaultTOML = `# Nest client config (edit these values)
host = "10.90.0.1"
user = "nest"
port = 22
identity_file = "~/.ssh/id_ed25519_nest"
share = "//10.90.0.1/nest"
mount_point = "~/nest"
project_root = "D:/nest/projects"
moonlight_app = "/Applications/Moonlight.app/Contents/MacOS/Moonlight"
moonlight_host = "10.90.0.1"
`

// Path returns the default config file path.
func Path() (string, error) {
	dir, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "nest", "config.toml"), nil
}

// InitDefault writes a starter config if one does not exist.
// created is true when a new file was written.
func InitDefault() (path string, created bool, err error) {
	path, err = Path()
	if err != nil {
		return "", false, err
	}
	if _, err := os.Stat(path); err == nil {
		return path, false, nil
	} else if !errors.Is(err, os.ErrNotExist) {
		return "", false, err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return "", false, err
	}
	if err := os.WriteFile(path, []byte(defaultTOML), 0o600); err != nil {
		return "", false, err
	}
	return path, true, nil
}

// Load reads and parses the Nest config.
func Load() (*Config, string, error) {
	path, err := Path()
	if err != nil {
		return nil, "", err
	}
	data, err := os.ReadFile(path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return nil, path, fmt.Errorf("no config at %s (run: nest init)", path)
		}
		return nil, path, err
	}
	cfg, err := parseSimpleTOML(string(data))
	if err != nil {
		return nil, path, err
	}
	if cfg.Host == "" || cfg.User == "" {
		return nil, path, fmt.Errorf("%s: host and user are required", path)
	}
	if cfg.Port == 0 {
		cfg.Port = 22
	}
	return cfg, path, nil
}
