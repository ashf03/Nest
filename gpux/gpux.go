package gpux

import (
	"fmt"
	"os"
	"os/exec"
	"strings"

	"github.com/ashmanvi/nest/config"
)

// CommandLine returns the argv used to start Moonlight against the Nest host.
func CommandLine(cfg *config.Config) (argv []string, err error) {
	app := strings.TrimSpace(cfg.MoonlightApp)
	if app == "" {
		return nil, fmt.Errorf("moonlight_app is empty in config")
	}
	app, err = config.ExpandHome(app)
	if err != nil {
		return nil, err
	}
	host := strings.TrimSpace(cfg.MoonlightHost)
	if host == "" {
		host = cfg.Host
	}
	if host == "" {
		return nil, fmt.Errorf("moonlight_host and host are empty in config")
	}
	return []string{app, "stream", host}, nil
}

// Launch starts Moonlight with stdin/stdout/stderr attached.
func Launch(cfg *config.Config) error {
	argv, err := CommandLine(cfg)
	if err != nil {
		return err
	}
	if _, err := os.Stat(argv[0]); err != nil {
		return fmt.Errorf("moonlight_app %s: %w", argv[0], err)
	}
	cmd := exec.Command(argv[0], argv[1:]...)
	cmd.Stdin = os.Stdin
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	return cmd.Run()
}

// FormatShell prints a copy-pasteable command line.
func FormatShell(argv []string) string {
	parts := make([]string, len(argv))
	for i, a := range argv {
		if strings.ContainsAny(a, " \t\"'") {
			parts[i] = fmt.Sprintf("%q", a)
		} else {
			parts[i] = a
		}
	}
	return strings.Join(parts, " ")
}
