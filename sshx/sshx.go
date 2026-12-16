package sshx

import (
	"bytes"
	"fmt"
	"net"
	"os"
	"os/exec"
	"strconv"
	"time"

	"github.com/ashmanvi/nest/config"
)

// DialTimeout is how long doctor waits for TCP to the SSH port.
const DialTimeout = 5 * time.Second

// CheckTCP dials host:port from config.
func CheckTCP(cfg *config.Config) error {
	addr := net.JoinHostPort(cfg.Host, strconv.Itoa(cfg.Port))
	conn, err := net.DialTimeout("tcp", addr, DialTimeout)
	if err != nil {
		return fmt.Errorf("tcp %s: %w", addr, err)
	}
	_ = conn.Close()
	return nil
}

// Run runs a remote command over ssh using the Nest config. stdout/stderr are captured.
func Run(cfg *config.Config, remote string) (string, string, error) {
	args, err := baseArgs(cfg, true)
	if err != nil {
		return "", "", err
	}
	args = append(args, remote)
	cmd := exec.Command("ssh", args...)
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	err = cmd.Run()
	return stdout.String(), stderr.String(), err
}

// Attach runs ssh with the current stdin/stdout/stderr (interactive shell or passthrough).
// extra is appended after user@host (remote command and ssh flags the user passes).
func Attach(cfg *config.Config, extra []string) error {
	args, err := baseArgs(cfg, false)
	if err != nil {
		return err
	}
	args = append(args, extra...)
	cmd := exec.Command("ssh", args...)
	cmd.Stdin = os.Stdin
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	return cmd.Run()
}

func baseArgs(cfg *config.Config, batch bool) ([]string, error) {
	target := fmt.Sprintf("%s@%s", cfg.User, cfg.Host)
	args := []string{
		"-o", "ConnectTimeout=5",
		"-p", strconv.Itoa(cfg.Port),
	}
	if batch {
		args = append([]string{"-o", "BatchMode=yes"}, args...)
	}
	if cfg.IdentityFile != "" {
		id, err := config.ExpandHome(cfg.IdentityFile)
		if err != nil {
			return nil, err
		}
		if _, err := os.Stat(id); err != nil {
			return nil, fmt.Errorf("identity_file %s: %w", id, err)
		}
		args = append(args, "-i", id)
	}
	args = append(args, target)
	return args, nil
}

// WindowsStatusRemote is a PowerShell one-liner for nest status on a Windows host.
const WindowsStatusRemote = `powershell -NoProfile -Command "$os=Get-CimInstance Win32_OperatingSystem; Write-Output ('boot: ' + $os.LastBootUpTime); Get-CimInstance Win32_LogicalDisk -Filter 'DriveType=3' | ForEach-Object { Write-Output ('disk ' + $_.DeviceID + ' free_gb=' + [math]::Round($_.FreeSpace/1GB,1) + ' size_gb=' + [math]::Round($_.Size/1GB,1)) }; Get-CimInstance Win32_VideoController | ForEach-Object { if ($_.Name) { Write-Output ('gpu: ' + $_.Name) } }"`
