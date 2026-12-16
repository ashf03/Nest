package mountx

import (
	"fmt"
	"os"
	"os/exec"
	"runtime"
	"strings"

	"github.com/ashmanvi/nest/config"
)

// EnsureMounted mounts if needed. If the share is already mounted (Finder or nest), reuses it.
func EnsureMounted(cfg *config.Config) (mountPoint string, already bool, err error) {
	if strings.TrimSpace(cfg.Share) == "" {
		return "", false, fmt.Errorf("share is empty in config")
	}
	if point, ok := findShareMount(cfg); ok {
		return point, true, nil
	}
	if strings.TrimSpace(cfg.MountPoint) == "" {
		return "", false, fmt.Errorf("mount_point is empty in config")
	}
	point, err := config.ExpandHome(cfg.MountPoint)
	if err != nil {
		return "", false, err
	}
	mounted, err := isMountedAt(point)
	if err != nil {
		return "", false, err
	}
	if mounted {
		return point, true, nil
	}
	point, err = Mount(cfg)
	return point, false, err
}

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

	if point, ok := findShareMount(cfg); ok {
		return point, fmt.Errorf("already mounted at %s", point)
	}

	point, err := config.ExpandHome(cfg.MountPoint)
	if err != nil {
		return "", err
	}
	if mounted, err := isMountedAt(point); err != nil {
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

// Umount unmounts the active share (configured mount point, or wherever it is mounted).
func Umount(cfg *config.Config) (mountPoint string, err error) {
	if runtime.GOOS != "darwin" {
		return "", fmt.Errorf("umount is only implemented on macOS for now")
	}

	point := ""
	if p, ok := findShareMount(cfg); ok {
		point = p
	} else if strings.TrimSpace(cfg.MountPoint) != "" {
		point, err = config.ExpandHome(cfg.MountPoint)
		if err != nil {
			return "", err
		}
	} else {
		return "", fmt.Errorf("share is not mounted")
	}

	mounted, err := isMountedAt(point)
	if err != nil {
		return "", err
	}
	if !mounted {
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

	if strings.Contains(share, "@") {
		return share, nil
	}
	if strings.HasPrefix(share, "//") {
		rest := strings.TrimPrefix(share, "//")
		return fmt.Sprintf("//%s@%s", cfg.User, rest), nil
	}
	return "", fmt.Errorf("share must look like //host/name, got %q", cfg.Share)
}

// shareLeaf returns the share name, e.g. nest2 from //10.90.0.1/nest2
func shareLeaf(share string) string {
	share = strings.TrimPrefix(strings.TrimSpace(share), "smb:")
	share = strings.TrimRight(share, "/")
	i := strings.LastIndex(share, "/")
	if i < 0 || i == len(share)-1 {
		return ""
	}
	return share[i+1:]
}

func findShareMount(cfg *config.Config) (string, bool) {
	leaf := shareLeaf(cfg.Share)
	if leaf == "" {
		return "", false
	}
	out, err := exec.Command("mount").Output()
	if err != nil {
		return "", false
	}
	// Example: //fresh@10.90.0.1/nest2 on /Volumes/nest2 (smbfs, ...)
	needle := "/" + leaf + " on "
	for _, line := range strings.Split(string(out), "\n") {
		if !strings.Contains(line, "smbfs") {
			continue
		}
		idx := strings.Index(line, needle)
		if idx < 0 {
			continue
		}
		rest := line[idx+len(needle):]
		point, _, ok := strings.Cut(rest, " (")
		if !ok {
			continue
		}
		return point, true
	}
	return "", false
}

func isMountedAt(point string) (bool, error) {
	out, err := exec.Command("mount").Output()
	if err != nil {
		return false, fmt.Errorf("mount: %w", err)
	}
	for _, line := range strings.Split(string(out), "\n") {
		if strings.Contains(line, " on "+point+" ") || strings.HasSuffix(line, " on "+point) {
			return true, nil
		}
	}
	return false, nil
}
