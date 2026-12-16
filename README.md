# Nest

Nest is a small open source CLI for using a powerful Windows machine as local compute next to your everyday laptop. You keep the keyboard on your Mac (or another client). Heavy work runs on the Windows host over a fast private link.

Nest combines SSH, shared storage, optional GPU streaming (Sunshine on the host, Moonlight on the client), and a short command list so that feels like one workflow. It does not share RAM or tunnel a GPU over PCI. Processes run on the host. You drive them from the client.

## Install

Needs Go 1.22+. From the repo root (you run this):

```text
make install
```

That installs the `nest` binary into `$(go env GOPATH)/bin` (usually `~/go/bin`). Put that directory on your PATH if it is not already. In `~/.zshrc`:

```text
export PATH="$(go env GOPATH)/bin:$PATH"
```

Then open a new terminal and check:

```text
nest version
```

To remove it later: `make uninstall`.

Without Make: `go install ./cmd/nest` from the repo root does the same thing.

## Daily use

```text
nest              # reconnect: ssh check + mount + where you left off
nest go           # ssh into last project
nest use c        # work on C:\nest\projects
nest use e        # work on E:\nest\projects
nest open myproj  # remember a project
nest ssh          # plain shell
nest gpu          # Moonlight
```

First time: `nest init`, edit `~/.config/nest/config.toml` if needed, share `nest` (C:) and `nest-e` (E:) on Windows, then `nest up`.

Layout: `cmd/nest`, `config/`, `sshx/`, `mountx/`, `openx/`, `gpux/`.

## Docs

**Start here:** [docs/getting-started.md](docs/getting-started.md) (Windows, then Mac). Full docs: [docs/](docs/README.md).

## Principles

1. You own the shell. Nobody else runs your commands.
2. Wire first for desk use. VPN is optional for away.
3. Least privilege: SSH keys, tight firewall on the Nest link.
4. Keep project data on the host disk.

## Contributing

See [CONTRIBUTING.md](CONTRIBUTING.md) and [CODE_OF_CONDUCT.md](CODE_OF_CONDUCT.md).

## License

Copyright 2026 Ash Manvi. Apache License 2.0. See [LICENSE](LICENSE).
