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
		printUsage(os.Stderr)
		return 2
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
		fmt.Println("edit host, user, and share values, then run: nest doctor")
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
	fmt.Printf("ok   config  %s\n", path)
	fmt.Printf("     host    %s@%s:%d\n", cfg.User, cfg.Host, cfg.Port)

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
		fmt.Printf("ok   identity_file  %s\n", id)
	} else {
		fmt.Println("warn identity_file  not set (ssh will use agent/defaults)")
	}

	if err := sshx.CheckTCP(cfg); err != nil {
		fmt.Fprintf(os.Stderr, "fail tcp: %v\n", err)
		return 1
	}
	fmt.Println("ok   tcp    reachable")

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
	fmt.Println("ok   ssh    authenticated")
	fmt.Println("nest doctor: all checks passed")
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
	point, err := mountx.Mount(cfg)
	if err != nil {
		fmt.Fprintf(os.Stderr, "nest mount: %v\n", err)
		return 1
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
	fmt.Printf("host:  %s\n", paths.Host)
	if paths.Local != "" {
		fmt.Printf("local: %s\n", paths.Local)
	}
	fmt.Printf("ssh:   nest ssh\n")
	fmt.Printf("       then: cd %s\n", paths.Host)
	return 0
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
	fmt.Fprint(w, `nest is a client CLI for using a Windows host as local compute.

Usage:
  nest <command> [args]

Commands:
  init      write a starter client config
  doctor    check config, tcp, and ssh
  status    show host boot time, disks, and gpu
  ssh       open a shell on the host (extra args passed to ssh)
  mount     mount the configured SMB share (macOS)
  umount    unmount the configured share (also: unmount)
  open      print host (and local) paths for a project
  gpu       launch Moonlight stream (use --print to show the command)
  version   print nest version
  help      show this help

`)
}
