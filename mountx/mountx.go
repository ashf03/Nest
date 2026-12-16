package mountx

import (
	"fmt"
	"os"
	"os/exec"
	"runtime"
	"strings"

	"github.com/ashmanvi/nest/config"
)

// Mount mounts the configured SMB share at the configured mount point (macOS first).
func Mount(cfg *config.Config) (mountPoint string, err error) {
	if runtime.GOOS != "darwin" {
		return "", fmt.Errorf("mount is only implemented on macOS for now")
	}
	if strings.TrimSpace(cfg.Share) == "" {
		return "", fmt.Errorf("share is empty in config")
	}
	if strings.TrimSpace(cfg.MountPoint) == "" {
		return "", fmt.Errorf("mount_point is empty in config")
	}

	point, err := config.ExpandHome(cfg.MountPoint)
	if err != nil {
		return "", err
	}
	if mounted, err := isMounted(point); err != nil {
		return "", err
	} else if mounted {
		return point, fmt.Errorf("already mounted at %s", point)
	}

	if err := os.MkdirAll(point, 0o755); err != nil {
		return "", err
	}

	url, err := smbURL(cfg)
	if err != nil {
		return "", err
	}

	cmd := exec.Command("mount_smbfs", url, point)
	cmd.Stdin = os.Stdin
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	if err := cmd.Run(); err != nil {
		return "", fmt.Errorf("mount_smbfs: %w", err)
	}
	return point, nil
}

// Umount unmounts the configured mount point.
func Umount(cfg *config.Config) (mountPoint string, err error) {
	if runtime.GOOS != "darwin" {
		return "", fmt.Errorf("umount is only implemented on macOS for now")
	}
	if strings.TrimSpace(cfg.MountPoint) == "" {
		return "", fmt.Errorf("mount_point is empty in config")
	}

	point, err := config.ExpandHome(cfg.MountPoint)
	if err != nil {
		return "", err
	}
	if mounted, err := isMounted(point); err != nil {
		return "", err
	} else if !mounted {
		return point, fmt.Errorf("nothing mounted at %s", point)
	}

	cmd := exec.Command("umount", point)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	if err := cmd.Run(); err != nil {
		return "", fmt.Errorf("umount: %w", err)
	}
	return point, nil
}

func smbURL(cfg *config.Config) (string, error) {
	share := strings.TrimSpace(cfg.Share)
	share = strings.TrimPrefix(share, "smb:")

	// Already has user@ : //user@host/share
	if strings.Contains(share, "@") {
		return share, nil
	}
	// //host/share -> //user@host/share
	if strings.HasPrefix(share, "//") {
		rest := strings.TrimPrefix(share, "//")
		return fmt.Sprintf("//%s@%s", cfg.User, rest), nil
	}
	return "", fmt.Errorf("share must look like //host/name, got %q", cfg.Share)
}

func isMounted(point string) (bool, error) {
	out, err := exec.Command("mount").Output()
	if err != nil {
		return false, fmt.Errorf("mount: %w", err)
	}
	// Match path as a mount target (space before point or " on point ").
	for _, line := range strings.Split(string(out), "\n") {
		if strings.Contains(line, " on "+point+" ") || strings.HasSuffix(line, " on "+point) {
			return true, nil
		}
	}
	return false, nil
}
