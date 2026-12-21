package main

import (
	"errors"
	"fmt"
	"os"
	"os/exec"

	"github.com/ashmanvi/nest/azurex"
	"github.com/ashmanvi/nest/config"
)

func cmdAzure(args []string) int {
	if len(args) == 0 {
		return azureHelp()
	}
	switch args[0] {
	case "help", "--help", "-h":
		return azureHelp()
	case "login":
		return azureLogin(args[1:])
	case "up":
		return azureUp(args[1:])
	case "ssh":
		return azureSSH(args[1:])
	case "status":
		return azureStatus(args[1:])
	case "ip":
		return azureIP(args[1:])
	case "start":
		return azureStart(args[1:])
	case "stop":
		return azureStop(args[1:])
	default:
		fmt.Fprintf(os.Stderr, "nest azure: unknown command %q\n\n", args[0])
		azureHelp()
		return 2
	}
}

func azureHelp() int {
	fmt.Print(`nest azure — operate an Azure GPU VM

  nest azure login     sign in with the Azure CLI
  nest azure up        create group/VM if needed, start if stopped, print IP
  nest azure ssh       open a shell on the VM
  nest azure status    power state and public IP
  nest azure ip        print public IP
  nest azure start     start a stopped VM
  nest azure stop      deallocate the VM to stop compute billing

Config keys: azure_resource_group, azure_location, azure_vm, azure_size, azure_image, azure_user
`)
	return 0
}

func azureLogin(args []string) int {
	if len(args) > 0 {
		fmt.Fprintln(os.Stderr, "nest azure login: unexpected arguments")
		return 2
	}
	if err := azurex.Login(); err != nil {
		fmt.Fprintf(os.Stderr, "nest azure login: %v\n", err)
		return 1
	}
	return 0
}

func azureUp(args []string) int {
	if len(args) > 0 {
		fmt.Fprintln(os.Stderr, "nest azure up: unexpected arguments")
		return 2
	}
	cfg, err := config.LoadRaw()
	if err != nil {
		fmt.Fprintf(os.Stderr, "nest azure up: %v\n", err)
		return 1
	}
	ip, err := azurex.Up(cfg)
	if err != nil {
		fmt.Fprintf(os.Stderr, "nest azure up: %v\n", err)
		return 1
	}
	fmt.Printf("ip     %s\n", ip)
	fmt.Printf("ssh    nest azure ssh\n")
	return 0
}

func azureSSH(args []string) int {
	cfg, err := config.LoadRaw()
	if err != nil {
		fmt.Fprintf(os.Stderr, "nest azure ssh: %v\n", err)
		return 1
	}
	if err := azurex.SSH(cfg, args); err != nil {
		var exitErr *exec.ExitError
		if errors.As(err, &exitErr) {
			return exitErr.ExitCode()
		}
		fmt.Fprintf(os.Stderr, "nest azure ssh: %v\n", err)
		return 1
	}
	return 0
}

func azureStatus(args []string) int {
	if len(args) > 0 {
		fmt.Fprintln(os.Stderr, "nest azure status: unexpected arguments")
		return 2
	}
	cfg, err := config.LoadRaw()
	if err != nil {
		fmt.Fprintf(os.Stderr, "nest azure status: %v\n", err)
		return 1
	}
	if err := azurex.LoggedIn(); err != nil {
		fmt.Fprintf(os.Stderr, "nest azure status: %v\n", err)
		return 1
	}
	state, err := azurex.PowerState(cfg)
	if err != nil {
		fmt.Fprintf(os.Stderr, "nest azure status: %v\n", err)
		return 1
	}
	fmt.Printf("vm     %s\n", cfg.AzureVM)
	fmt.Printf("group  %s\n", cfg.AzureResourceGroup)
	fmt.Printf("state  %s\n", state)
	if ip, err := azurex.PublicIP(cfg); err == nil {
		fmt.Printf("ip     %s\n", ip)
	}
	return 0
}

func azureIP(args []string) int {
	if len(args) > 0 {
		fmt.Fprintln(os.Stderr, "nest azure ip: unexpected arguments")
		return 2
	}
	cfg, err := config.LoadRaw()
	if err != nil {
		fmt.Fprintf(os.Stderr, "nest azure ip: %v\n", err)
		return 1
	}
	if err := azurex.LoggedIn(); err != nil {
		fmt.Fprintf(os.Stderr, "nest azure ip: %v\n", err)
		return 1
	}
	ip, err := azurex.PublicIP(cfg)
	if err != nil {
		fmt.Fprintf(os.Stderr, "nest azure ip: %v\n", err)
		return 1
	}
	fmt.Println(ip)
	return 0
}

func azureStart(args []string) int {
	if len(args) > 0 {
		fmt.Fprintln(os.Stderr, "nest azure start: unexpected arguments")
		return 2
	}
	cfg, err := config.LoadRaw()
	if err != nil {
		fmt.Fprintf(os.Stderr, "nest azure start: %v\n", err)
		return 1
	}
	if err := azurex.Start(cfg); err != nil {
		fmt.Fprintf(os.Stderr, "nest azure start: %v\n", err)
		return 1
	}
	return 0
}

func azureStop(args []string) int {
	if len(args) > 0 {
		fmt.Fprintln(os.Stderr, "nest azure stop: unexpected arguments")
		return 2
	}
	cfg, err := config.LoadRaw()
	if err != nil {
		fmt.Fprintf(os.Stderr, "nest azure stop: %v\n", err)
		return 1
	}
	if err := azurex.Stop(cfg); err != nil {
		fmt.Fprintf(os.Stderr, "nest azure stop: %v\n", err)
		return 1
	}
	fmt.Println("deallocated. compute billing stops. disk and IP resources may still bill.")
	return 0
}
