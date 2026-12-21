package main

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"strings"

	"github.com/ashmanvi/nest/config"
	"github.com/ashmanvi/nest/gpux"
	"github.com/ashmanvi/nest/mountx"
	"github.com/ashmanvi/nest/openx"
	"github.com/ashmanvi/nest/sshx"
)

const version = "0.1.0-dev"

func main() {
	os.Exit(run(os.Args[1:]))
}

func run(args []string) int {
	if len(args) == 0 {
		return cmdUp(nil)
	}

	switch args[0] {
	case "version", "--version", "-V":
		fmt.Printf("nest %s\n", version)
		return 0
	case "help", "--help", "-h":
		printUsage(os.Stdout)
		return 0
	case "init":
		return cmdInit(args[1:])
	case "doctor":
		return cmdDoctor(args[1:])
	case "status":
		return cmdStatus(args[1:])
	case "ssh":
		return cmdSSH(args[1:])
	case "mount":
		return cmdMount(args[1:])
	case "umount", "unmount":
		return cmdUmount(args[1:])
	case "open":
		return cmdOpen(args[1:])
	case "gpu":
		return cmdGPU(args[1:])
	case "use":
		return cmdUse(args[1:])
	case "up":
		return cmdUp(args[1:])
	case "go":
		return cmdGo(args[1:])
	case "azure":
		return cmdAzure(args[1:])
	default:
		fmt.Fprintf(os.Stderr, "nest: unknown command %q\n\n", args[0])
		printUsage(os.Stderr)
		return 2
	}
}

func cmdInit(args []string) int {
	if len(args) > 0 {
		fmt.Fprintln(os.Stderr, "nest init: unexpected arguments")
		return 2
	}

	path, created, err := config.InitDefault()
	if err != nil {
		fmt.Fprintf(os.Stderr, "nest init: %v\n", err)
		return 1
	}
	if created {
		fmt.Printf("wrote %s\n", path)
		fmt.Println("edit host/user if needed, then: nest up")
		return 0
	}
	fmt.Printf("already exists: %s\n", path)
	fmt.Println("edit that file, or remove it and run nest init again")
	return 0
}

func cmdDoctor(args []string) int {
	if len(args) > 0 {
		fmt.Fprintln(os.Stderr, "nest doctor: unexpected arguments")
		return 2
	}
	cfg, path, err := config.Load()
	if err != nil {
		fmt.Fprintf(os.Stderr, "nest doctor: %v\n", err)
		return 1
	}
	return runDoctor(cfg, path, true)
}

func runDoctor(cfg *config.Config, path string, verbose bool) int {
	if verbose {
		fmt.Printf("ok   config  %s\n", path)
		fmt.Printf("     host    %s@%s:%d\n", cfg.User, cfg.Host, cfg.Port)
		fmt.Printf("     disk    %s  share %s\n", cfg.ActiveDisk, cfg.Share)
	}

	if cfg.IdentityFile != "" {
		id, err := config.ExpandHome(cfg.IdentityFile)
		if err != nil {
			fmt.Fprintf(os.Stderr, "fail identity_file: %v\n", err)
			return 1
		}
		if _, err := os.Stat(id); err != nil {
			fmt.Fprintf(os.Stderr, "fail identity_file: %v\n", err)
			return 1
		}
		if verbose {
			fmt.Printf("ok   identity_file  %s\n", id)
		}
	} else if verbose {
		fmt.Println("warn identity_file  not set (ssh will use agent/defaults)")
	}

	if err := sshx.CheckTCP(cfg); err != nil {
		fmt.Fprintf(os.Stderr, "fail tcp: %v\n", err)
		return 1
	}
	if verbose {
		fmt.Println("ok   tcp    reachable")
	}

	out, errOut, err := sshx.Run(cfg, "echo nest-ok")
	if err != nil {
		fmt.Fprintf(os.Stderr, "fail ssh: %v\n", err)
		if strings.TrimSpace(errOut) != "" {
			fmt.Fprint(os.Stderr, errOut)
		}
		return 1
	}
	if !strings.Contains(out, "nest-ok") {
		fmt.Fprintf(os.Stderr, "fail ssh: unexpected output %q\n", strings.TrimSpace(out))
		return 1
	}
	if verbose {
		fmt.Println("ok   ssh    authenticated")
		fmt.Println("nest doctor: all checks passed")
	}
	return 0
}

func cmdStatus(args []string) int {
	if len(args) > 0 {
		fmt.Fprintln(os.Stderr, "nest status: unexpected arguments")
		return 2
	}

	cfg, _, err := config.Load()
	if err != nil {
		fmt.Fprintf(os.Stderr, "nest status: %v\n", err)
		return 1
	}

	out, errOut, err := sshx.Run(cfg, sshx.WindowsStatusRemote)
	if err != nil {
		fmt.Fprintf(os.Stderr, "nest status: %v\n", err)
		if strings.TrimSpace(errOut) != "" {
			fmt.Fprint(os.Stderr, errOut)
		}
		return 1
	}
	fmt.Printf("disk: %s\n", cfg.ActiveDisk)
	if cfg.LastProject != "" {
		fmt.Printf("last: %s\n", cfg.LastProject)
	}
	fmt.Print(out)
	if !strings.HasSuffix(out, "\n") && out != "" {
		fmt.Println()
	}
	return 0
}

func cmdSSH(args []string) int {
	cfg, _, err := config.Load()
	if err != nil {
		fmt.Fprintf(os.Stderr, "nest ssh: %v\n", err)
		return 1
	}
	if err := sshx.Attach(cfg, args); err != nil {
		var exitErr *exec.ExitError
		if errors.As(err, &exitErr) {
			return exitErr.ExitCode()
		}
		fmt.Fprintf(os.Stderr, "nest ssh: %v\n", err)
		return 1
	}
	return 0
}

func cmdMount(args []string) int {
	if len(args) > 0 {
		fmt.Fprintln(os.Stderr, "nest mount: unexpected arguments")
		return 2
	}
	cfg, _, err := config.Load()
	if err != nil {
		fmt.Fprintf(os.Stderr, "nest mount: %v\n", err)
		return 1
	}
	point, already, err := mountx.EnsureMounted(cfg)
	if err != nil {
		fmt.Fprintf(os.Stderr, "nest mount: %v\n", err)
		return 1
	}
	if already {
		fmt.Printf("already mounted %s at %s\n", cfg.Share, point)
		return 0
	}
	fmt.Printf("mounted %s at %s\n", cfg.Share, point)
	return 0
}

func cmdUmount(args []string) int {
	if len(args) > 0 {
		fmt.Fprintln(os.Stderr, "nest umount: unexpected arguments")
		return 2
	}
	cfg, _, err := config.Load()
	if err != nil {
		fmt.Fprintf(os.Stderr, "nest umount: %v\n", err)
		return 1
	}
	point, err := mountx.Umount(cfg)
	if err != nil {
		fmt.Fprintf(os.Stderr, "nest umount: %v\n", err)
		return 1
	}
	fmt.Printf("unmounted %s\n", point)
	return 0
}

func cmdOpen(args []string) int {
	if len(args) != 1 {
		fmt.Fprintln(os.Stderr, "usage: nest open <project>")
		return 2
	}
	cfg, _, err := config.Load()
	if err != nil {
		fmt.Fprintf(os.Stderr, "nest open: %v\n", err)
		return 1
	}
	paths, err := openx.Resolve(cfg, args[0])
	if err != nil {
		fmt.Fprintf(os.Stderr, "nest open: %v\n", err)
		return 1
	}
	_ = config.SetLastProject(args[0])
	fmt.Printf("disk:  %s\n", cfg.ActiveDisk)
	fmt.Printf("host:  %s\n", paths.Host)
	if paths.Local != "" {
		fmt.Printf("local: %s\n", paths.Local)
	}
	fmt.Println("next:  nest go    # ssh into this project")
	return 0
}

func cmdUse(args []string) int {
	if len(args) != 1 || (args[0] != "c" && args[0] != "e" && args[0] != "C" && args[0] != "E") {
		fmt.Fprintln(os.Stderr, "usage: nest use c|e")
		return 2
	}
	disk := strings.ToLower(args[0])
	cfg, err := config.SetActiveDisk(disk)
	if err != nil {
		fmt.Fprintf(os.Stderr, "nest use: %v\n", err)
		return 1
	}
	fmt.Printf("using disk %s\n", cfg.ActiveDisk)
	fmt.Printf("  share:  %s\n", cfg.Share)
	fmt.Printf("  mount:  %s\n", cfg.MountPoint)
	fmt.Printf("  root:   %s\n", cfg.ProjectRoot)
	fmt.Println("next: nest up")
	return 0
}

func cmdUp(args []string) int {
	if len(args) > 0 {
		fmt.Fprintln(os.Stderr, "nest up: unexpected arguments")
		return 2
	}
	cfg, confPath, err := config.Load()
	if err != nil {
		fmt.Fprintf(os.Stderr, "nest up: %v\n", err)
		return 1
	}

	fmt.Println("nest up")
	if runDoctor(cfg, confPath, false) != 0 {
		fmt.Fprintln(os.Stderr, "nest up: host not ready (plug cable / power Windows / check ssh)")
		return 1
	}
	fmt.Printf("ok   ssh     %s@%s\n", cfg.User, cfg.Host)

	point, already, err := mountx.EnsureMounted(cfg)
	if err != nil {
		fmt.Fprintf(os.Stderr, "nest up: mount: %v\n", err)
		fmt.Fprintln(os.Stderr, "tip: connect the share once in Finder if macOS needs a password")
		return 1
	}
	if already {
		fmt.Printf("ok   mount   %s (already)\n", point)
	} else {
		fmt.Printf("ok   mount   %s\n", point)
	}

	fmt.Printf("ok   disk    %s → %s\n", cfg.ActiveDisk, cfg.ProjectRoot)
	if cfg.LastProject != "" {
		paths, err := openx.Resolve(cfg, cfg.LastProject)
		if err == nil {
			fmt.Printf("ok   last    %s\n", cfg.LastProject)
			fmt.Printf("     host    %s\n", paths.Host)
			if paths.Local != "" {
				fmt.Printf("     local   %s\n", paths.Local)
			}
		} else {
			fmt.Printf("ok   last    %s\n", cfg.LastProject)
		}
		fmt.Println()
		fmt.Println("ready — nest go     # resume last project over ssh")
		fmt.Println("        nest ssh    # plain shell")
		fmt.Println("        nest use c  # switch to C:")
		fmt.Println("        nest use e  # switch to E:")
	} else {
		fmt.Println()
		fmt.Println("ready — no last project yet")
		fmt.Println("        nest open myproject")
		fmt.Println("        nest go")
		fmt.Println("        nest ssh")
	}
	return 0
}

func cmdGo(args []string) int {
	if len(args) > 1 {
		fmt.Fprintln(os.Stderr, "usage: nest go [project]")
		return 2
	}
	cfg, confPath, err := config.Load()
	if err != nil {
		fmt.Fprintf(os.Stderr, "nest go: %v\n", err)
		return 1
	}
	if runDoctor(cfg, confPath, false) != 0 {
		return 1
	}
	if _, _, err := mountx.EnsureMounted(cfg); err != nil {
		fmt.Fprintf(os.Stderr, "nest go: mount: %v\n", err)
		return 1
	}

	project := cfg.LastProject
	if len(args) == 1 {
		project = args[0]
		_ = config.SetLastProject(project)
		cfg.LastProject = project
	}
	if project == "" {
		fmt.Fprintln(os.Stderr, "nest go: no last project — run: nest open <name>")
		return 1
	}
	paths, err := openx.Resolve(cfg, project)
	if err != nil {
		fmt.Fprintf(os.Stderr, "nest go: %v\n", err)
		return 1
	}

	// Windows cmd: cd /d <path> then start an interactive PowerShell.
	winPath := strings.ReplaceAll(paths.Host, "/", "\\")
	remote := fmt.Sprintf("cd /d %s && powershell -NoExit", quoteForCmd(winPath))
	fmt.Printf("resuming %s on disk %s\n", project, cfg.ActiveDisk)
	if err := sshx.Attach(cfg, []string{remote}); err != nil {
		var exitErr *exec.ExitError
		if errors.As(err, &exitErr) {
			return exitErr.ExitCode()
		}
		fmt.Fprintf(os.Stderr, "nest go: %v\n", err)
		return 1
	}
	return 0
}

func quoteForCmd(p string) string {
	if strings.ContainsAny(p, " \t\"") {
		return `"` + strings.ReplaceAll(p, `"`, `""`) + `"`
	}
	return p
}

func cmdGPU(args []string) int {
	printOnly := false
	for _, a := range args {
		switch a {
		case "--print", "-p":
			printOnly = true
		default:
			fmt.Fprintf(os.Stderr, "nest gpu: unexpected argument %q\n", a)
			fmt.Fprintln(os.Stderr, "usage: nest gpu [--print]")
			return 2
		}
	}

	cfg, _, err := config.Load()
	if err != nil {
		fmt.Fprintf(os.Stderr, "nest gpu: %v\n", err)
		return 1
	}
	argv, err := gpux.CommandLine(cfg)
	if err != nil {
		fmt.Fprintf(os.Stderr, "nest gpu: %v\n", err)
		return 1
	}
	if printOnly {
		fmt.Println(gpux.FormatShell(argv))
		return 0
	}
	if err := gpux.Launch(cfg); err != nil {
		fmt.Fprintf(os.Stderr, "nest gpu: %v\n", err)
		fmt.Fprintf(os.Stderr, "try: %s\n", gpux.FormatShell(argv))
		return 1
	}
	return 0
}

func printUsage(w *os.File) {
	fmt.Fprint(w, `nest — use your Windows machine as local compute

Daily:
  nest           same as: nest up
  nest up        reconnect: check ssh, mount disk, show where you left off
  nest go        ssh into last project (or: nest go <project>)
  nest use c|e   switch between C: and E: project disks
  nest ssh       plain shell on the host
  nest open X    remember project X and print paths
  nest azure     Azure GPU VM: login, up, ssh, stop

Also:
  init doctor status mount umount gpu version help

`)
}
