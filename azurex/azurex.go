package azurex

import (
	"bytes"
	"fmt"
	"os"
	"os/exec"
	"strings"

	"github.com/ashmanvi/nest/config"
)

// CheckCLI ensures the Azure CLI is on PATH.
func CheckCLI() error {
	if _, err := exec.LookPath("az"); err != nil {
		return fmt.Errorf("azure cli not found: install az, then run nest azure login")
	}
	return nil
}

// Login runs az login with the current terminal attached.
func Login() error {
	if err := CheckCLI(); err != nil {
		return err
	}
	return attach("login")
}

// LoggedIn reports whether az account show succeeds.
func LoggedIn() error {
	if err := CheckCLI(); err != nil {
		return err
	}
	_, err := run("account", "show", "--query", "id", "-o", "tsv")
	if err != nil {
		return fmt.Errorf("not logged in (run: nest azure login)")
	}
	return nil
}

// Up creates the resource group and VM if needed, starts a stopped VM, and returns the public IP.
func Up(cfg *config.Config) (ip string, err error) {
	if err := LoggedIn(); err != nil {
		return "", err
	}
	fmt.Printf("group  %s (%s)\n", cfg.AzureResourceGroup, cfg.AzureLocation)
	if _, err := run("group", "create", "--name", cfg.AzureResourceGroup, "--location", cfg.AzureLocation, "-o", "none"); err != nil {
		return "", err
	}

	exists, err := vmExists(cfg)
	if err != nil {
		return "", err
	}
	if !exists {
		fmt.Printf("create %s  size %s\n", cfg.AzureVM, cfg.AzureSize)
		if err := attach(
			"vm", "create",
			"--resource-group", cfg.AzureResourceGroup,
			"--name", cfg.AzureVM,
			"--size", cfg.AzureSize,
			"--image", cfg.AzureImage,
			"--admin-username", cfg.AzureUser,
			"--generate-ssh-keys",
		); err != nil {
			return "", err
		}
	} else {
		state, err := PowerState(cfg)
		if err != nil {
			return "", err
		}
		fmt.Printf("vm     %s  %s\n", cfg.AzureVM, state)
		if !strings.Contains(strings.ToLower(state), "running") {
			fmt.Println("start  vm")
			if err := attach("vm", "start", "--resource-group", cfg.AzureResourceGroup, "--name", cfg.AzureVM); err != nil {
				return "", err
			}
		}
	}
	return PublicIP(cfg)
}

// PowerState returns the VM power state string.
func PowerState(cfg *config.Config) (string, error) {
	out, err := run(
		"vm", "get-instance-view",
		"--resource-group", cfg.AzureResourceGroup,
		"--name", cfg.AzureVM,
		"--query", "instanceView.statuses[?starts_with(code, 'PowerState/')].displayStatus",
		"-o", "tsv",
	)
	if err != nil {
		return "", err
	}
	return strings.TrimSpace(out), nil
}

// PublicIP returns the VM public IP.
func PublicIP(cfg *config.Config) (string, error) {
	out, err := run(
		"vm", "show", "-d",
		"--resource-group", cfg.AzureResourceGroup,
		"--name", cfg.AzureVM,
		"--query", "publicIps",
		"-o", "tsv",
	)
	if err != nil {
		return "", err
	}
	ip := strings.TrimSpace(out)
	if ip == "" {
		return "", fmt.Errorf("no public IP for %s", cfg.AzureVM)
	}
	return ip, nil
}

// Start starts a stopped VM.
func Start(cfg *config.Config) error {
	if err := LoggedIn(); err != nil {
		return err
	}
	return attach("vm", "start", "--resource-group", cfg.AzureResourceGroup, "--name", cfg.AzureVM)
}

// Stop deallocates the VM so compute billing stops.
func Stop(cfg *config.Config) error {
	if err := LoggedIn(); err != nil {
		return err
	}
	return attach("vm", "deallocate", "--resource-group", cfg.AzureResourceGroup, "--name", cfg.AzureVM)
}

// SSH opens a shell on the Azure VM.
func SSH(cfg *config.Config, extra []string) error {
	if err := LoggedIn(); err != nil {
		return err
	}
	ip, err := PublicIP(cfg)
	if err != nil {
		return err
	}
	args := []string{"-o", "StrictHostKeyChecking=accept-new"}
	if home, err := os.UserHomeDir(); err == nil {
		key := home + "/.ssh/id_rsa"
		if _, err := os.Stat(key); err == nil {
			args = append(args, "-i", key)
		}
	}
	args = append(args, fmt.Sprintf("%s@%s", cfg.AzureUser, ip))
	args = append(args, extra...)
	cmd := exec.Command("ssh", args...)
	cmd.Stdin = os.Stdin
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	return cmd.Run()
}

func vmExists(cfg *config.Config) (bool, error) {
	_, err := run("vm", "show", "--resource-group", cfg.AzureResourceGroup, "--name", cfg.AzureVM, "--query", "id", "-o", "tsv")
	if err != nil {
		// az returns non-zero when the VM is missing
		return false, nil
	}
	return true, nil
}

func run(args ...string) (string, error) {
	cmd := exec.Command("az", args...)
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	if err := cmd.Run(); err != nil {
		msg := strings.TrimSpace(stderr.String())
		if msg == "" {
			msg = err.Error()
		}
		return "", fmt.Errorf("az %s: %s", strings.Join(args, " "), msg)
	}
	return stdout.String(), nil
}

func attach(args ...string) error {
	cmd := exec.Command("az", args...)
	cmd.Stdin = os.Stdin
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("az %s: %w", strings.Join(args, " "), err)
	}
	return nil
}
