package config

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// Config is the client-side Nest settings file plus small session state.
type Config struct {
	Host          string
	User          string
	Port          int
	IdentityFile  string
	MoonlightApp  string
	MoonlightHost string

	// Dual disks (C and E). ActiveDisk selects which set is used.
	ActiveDisk string // "c" or "e"
	DiskCShare string
	DiskCMount string
	DiskCRoot  string
	DiskEShare string
	DiskEMount string
	DiskERoot  string

	// Legacy single-root fields (used if disk_* not set).
	Share       string
	MountPoint  string
	ProjectRoot string

	LastProject string // relative project name under active root

	AzureResourceGroup string
	AzureLocation      string
	AzureVM            string
	AzureSize          string
	AzureImage         string
	AzureUser          string
}

const defaultTOML = `# Nest client config
host = "10.90.0.1"
user = "fresh"
port = 22
identity_file = "~/.ssh/id_ed25519_nest"

# Which disk Nest uses right now: "c" or "e"
active_disk = "e"

# C: drive
disk_c_share = "//10.90.0.1/nest"
disk_c_mount = "~/nest-c"
disk_c_root = "C:/nest/projects"

# E: drive (big disk)
disk_e_share = "//10.90.0.1/nest2"
disk_e_mount = "~/nest-e"
disk_e_root = "E:/nest/projects"

moonlight_app = "/Applications/Moonlight.app/Contents/MacOS/Moonlight"
moonlight_host = "10.90.0.1"

# Azure GPU VM (optional)
azure_resource_group = "aleph-gpu"
azure_location = "eastus"
azure_vm = "visa-t4"
azure_size = "Standard_NC4as_T4_v3"
azure_image = "Ubuntu2204"
azure_user = "azureuser"
`

// Path returns the default config file path.
func Path() (string, error) {
	dir, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "nest", "config.toml"), nil
}

func statePath() (string, error) {
	dir, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "nest", "state.toml"), nil
}

// InitDefault writes a starter config if one does not exist.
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

// Load reads config and session state, then applies the active disk.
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
	_ = loadState(cfg)
	if cfg.Host == "" || cfg.User == "" {
		return nil, path, fmt.Errorf("%s: host and user are required", path)
	}
	if cfg.Port == 0 {
		cfg.Port = 22
	}
	if err := cfg.ApplyActiveDisk(); err != nil {
		return nil, path, err
	}
	cfg.ApplyAzureDefaults()
	return cfg, path, nil
}

// LoadRaw reads config if it exists and applies Azure defaults.
// Desk host fields are not required, so Azure commands work before nest init.
func LoadRaw() (*Config, error) {
	cfg := &Config{}
	path, err := Path()
	if err != nil {
		return nil, err
	}
	data, err := os.ReadFile(path)
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return nil, err
	}
	if err == nil {
		parsed, err := parseSimpleTOML(string(data))
		if err != nil {
			return nil, err
		}
		cfg = parsed
	}
	cfg.ApplyAzureDefaults()
	return cfg, nil
}

// ApplyAzureDefaults fills empty Azure fields with the starter GPU VM values.
func (c *Config) ApplyAzureDefaults() {
	if c.AzureResourceGroup == "" {
		c.AzureResourceGroup = "aleph-gpu"
	}
	if c.AzureLocation == "" {
		c.AzureLocation = "eastus"
	}
	if c.AzureVM == "" {
		c.AzureVM = "visa-t4"
	}
	if c.AzureSize == "" {
		c.AzureSize = "Standard_NC4as_T4_v3"
	}
	if c.AzureImage == "" {
		c.AzureImage = "Ubuntu2204"
	}
	if c.AzureUser == "" {
		c.AzureUser = "azureuser"
	}
}

// ApplyActiveDisk sets Share, MountPoint, and ProjectRoot from active_disk.
func (c *Config) ApplyActiveDisk() error {
	disk := strings.ToLower(strings.TrimSpace(c.ActiveDisk))
	if disk == "" {
		disk = "e"
		c.ActiveDisk = "e"
	}
	switch disk {
	case "c":
		if c.DiskCShare != "" {
			c.Share = c.DiskCShare
		}
		if c.DiskCMount != "" {
			c.MountPoint = c.DiskCMount
		}
		if c.DiskCRoot != "" {
			c.ProjectRoot = c.DiskCRoot
		}
	case "e":
		if c.DiskEShare != "" {
			c.Share = c.DiskEShare
		}
		if c.DiskEMount != "" {
			c.MountPoint = c.DiskEMount
		}
		if c.DiskERoot != "" {
			c.ProjectRoot = c.DiskERoot
		}
	default:
		return fmt.Errorf("active_disk must be \"c\" or \"e\", got %q", c.ActiveDisk)
	}
	if c.Share == "" || c.MountPoint == "" || c.ProjectRoot == "" {
		return fmt.Errorf("disk %q is missing share, mount, or project root in config", disk)
	}
	c.ActiveDisk = disk
	return nil
}

// SetActiveDisk switches C/E and saves session state.
func SetActiveDisk(disk string) (*Config, error) {
	cfg, _, err := Load()
	if err != nil {
		return nil, err
	}
	cfg.ActiveDisk = strings.ToLower(strings.TrimSpace(disk))
	if err := cfg.ApplyActiveDisk(); err != nil {
		return nil, err
	}
	if err := saveState(cfg); err != nil {
		return nil, err
	}
	return cfg, nil
}

// SetLastProject remembers where you left off.
func SetLastProject(name string) error {
	cfg, _, err := Load()
	if err != nil {
		return err
	}
	cfg.LastProject = strings.Trim(strings.ReplaceAll(name, "\\", "/"), "/")
	return saveState(cfg)
}

func loadState(cfg *Config) error {
	path, err := statePath()
	if err != nil {
		return err
	}
	data, err := os.ReadFile(path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return nil
		}
		return err
	}
	st, err := parseSimpleTOML(string(data))
	if err != nil {
		return err
	}
	if st.ActiveDisk != "" {
		cfg.ActiveDisk = st.ActiveDisk
	}
	if st.LastProject != "" {
		cfg.LastProject = st.LastProject
	}
	return nil
}

func saveState(cfg *Config) error {
	path, err := statePath()
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	body := fmt.Sprintf("active_disk = %q\nlast_project = %q\n", cfg.ActiveDisk, cfg.LastProject)
	return os.WriteFile(path, []byte(body), 0o600)
}
