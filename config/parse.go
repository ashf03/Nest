package config

import (
	"fmt"
	"strconv"
	"strings"
)

// parseSimpleTOML handles comments, blank lines, and key = "value" or key = number.
func parseSimpleTOML(src string) (*Config, error) {
	cfg := &Config{}
	lines := strings.Split(src, "\n")
	for i, line := range lines {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		key, val, ok := strings.Cut(line, "=")
		if !ok {
			return nil, fmt.Errorf("line %d: expected key = value", i+1)
		}
		key = strings.TrimSpace(key)
		val = strings.TrimSpace(val)
		if len(val) >= 2 && strings.HasPrefix(val, "\"") && strings.HasSuffix(val, "\"") {
			val = val[1 : len(val)-1]
		}
		switch key {
		case "host":
			cfg.Host = val
		case "user":
			cfg.User = val
		case "port":
			n, err := strconv.Atoi(val)
			if err != nil {
				return nil, fmt.Errorf("line %d: port: %w", i+1, err)
			}
			cfg.Port = n
		case "identity_file":
			cfg.IdentityFile = val
		case "share":
			cfg.Share = val
		case "mount_point":
			cfg.MountPoint = val
		case "project_root":
			cfg.ProjectRoot = val
		case "moonlight_app":
			cfg.MoonlightApp = val
		case "moonlight_host":
			cfg.MoonlightHost = val
		case "active_disk":
			cfg.ActiveDisk = val
		case "disk_c_share":
			cfg.DiskCShare = val
		case "disk_c_mount":
			cfg.DiskCMount = val
		case "disk_c_root":
			cfg.DiskCRoot = val
		case "disk_e_share":
			cfg.DiskEShare = val
		case "disk_e_mount":
			cfg.DiskEMount = val
		case "disk_e_root":
			cfg.DiskERoot = val
		case "last_project":
			cfg.LastProject = val
		case "azure_resource_group":
			cfg.AzureResourceGroup = val
		case "azure_location":
			cfg.AzureLocation = val
		case "azure_vm":
			cfg.AzureVM = val
		case "azure_size":
			cfg.AzureSize = val
		case "azure_image":
			cfg.AzureImage = val
		case "azure_user":
			cfg.AzureUser = val
		default:
			// ignore unknown keys for forward compatibility
		}
	}
	return cfg, nil
}
