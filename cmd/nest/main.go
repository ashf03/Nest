package main

import (
	"fmt"
	"os"

	"github.com/ashmanvi/nest/config"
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

func printUsage(w *os.File) {
	fmt.Fprint(w, `nest is a client CLI for using a Windows host as local compute.

Usage:
  nest <command>

Commands:
  init      write a starter client config
  version   print nest version
  help      show this help

`)
}
