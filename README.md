# Nest

Nest is a small open source CLI and a set of conventions for using a powerful Windows machine as local compute next to your everyday laptop. You keep the keyboard and editor on your Mac (or another client). Heavy work such as GPU jobs, large builds, and big datasets runs on the Windows box over a fast private link.

This repository will hold the client CLI, documentation for setting up the Windows host, and examples for day to day project workflows. The goal is a short set of commands that cover connect, sync or mount storage, open a project on the host, check status, and launch a GPU desktop stream when you need a full GUI.

## How it fits together

The Windows machine is the host. Your Mac or other laptop is the client. Prefer a wired link such as a direct Ethernet cable, a Thunderbolt bridge, or a fast switch, and treat Wi‑Fi as a fallback rather than the default path for desk work.

Nest does not pretend to share RAM or PCI devices across machines. It combines SSH, shared storage, optional GPU streaming (Sunshine on the host and Moonlight on the client), and a CLI so those pieces feel like one workflow instead of a pile of unrelated tools.

| Need | Approach |
|------|----------|
| Shell and remote editors | SSH and Remote SSH |
| Project files next to the GPU | SMB share or project sync driven by the CLI |
| GPU desktop apps | Sunshine on the host, Moonlight on the client |
| Training, CUDA, heavy jobs | Run on the host over SSH with data kept on host disk |
| Containers | Docker on the host, used from the client over SSH |

## The CLI (direction)

Commands will stay small and predictable. Exact names may shift while the tool is built, but the shape looks like this:

```text
nest init          # create local config for this client
nest doctor        # check link, SSH, share, and host basics
nest status        # uptime, disk, GPU name, reachability
nest ssh           # open a shell on the host
nest mount         # mount the project share
nest open <path>   # jump into a project on the host
nest gpu           # launch or point you at the GPU stream client
```

You run every install and every command yourself. The docs describe steps. Nothing in this project assumes another person or an agent runs your shell.

## Repository layout

```text
nest/
  README.md           # this file
  LICENSE             # Apache License 2.0
  CONTRIBUTING.md     # how to propose changes (added with the first code)
  docs/               # host setup, network, security, runbooks
  cmd/nest/           # CLI entrypoint (added when implementation starts)
  internal/           # CLI packages (config, ssh, mount, doctor, …)
  scripts/            # optional helpers you choose to run
  examples/           # sample configs and project layouts
  plan.md             # your private checklist only (gitignored, never push)
```

Language and module details will land when the first implementation commit lands. The layout above is the target so contributors know where things belong.

## Principles

1. You own the shell. Installs, reboots, firewall changes, and git commits are yours.
2. Wire first. Get the desk link right before adding remote VPN paths.
3. Least privilege. SSH keys, no password SSH once keys work, firewall rules limited to the Nest link.
4. One clear job per layer: network, identity, shell, files, GPU stream, then workloads.
5. Keep host data on the host. Do not shuttle large datasets across the link every run.
6. Ship for others. Public docs should work for a stranger who has a Windows host and a Unix client, not only for one personal desk.

## Status

Early scaffolding. License and this README are in place. Host setup docs, the CLI, and examples will arrive along the checklist in the maintainer’s local `plan.md` (not published).

## Contributing

Contribution guidelines will live in `CONTRIBUTING.md` once the first code lands. Until then, issues and clear proposals against this README’s scope are welcome. Please do not commit secrets, private keys, or host-specific passwords.

## License

Copyright 2026 Ash Manvi. Licensed under the Apache License, Version 2.0. See [LICENSE](LICENSE).
