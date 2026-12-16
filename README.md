# Nest

Nest is a small open source CLI for using a powerful Windows machine as local compute next to your everyday laptop. You keep the keyboard on your Mac (or another client). Heavy work runs on the Windows host over a fast private link.

Nest combines SSH, shared storage, optional GPU streaming (Sunshine on the host, Moonlight on the client), and a short command list so that feels like one workflow. It does not share RAM or tunnel a GPU over PCI. Processes run on the host. You drive them from the client.

## CLI (planned)

```text
nest init          # write ~/.config/nest/config.toml
nest doctor        # check config, tcp, and ssh
nest status        # host boot time, disks, GPU
nest ssh           # shell on the host (extra args passed through)
nest mount         # mount SMB share (macOS)
nest umount        # unmount share (also: unmount)
nest open <path>   # print host/local project paths
nest gpu           # Moonlight stream (--print to show command)
nest version
```

All planned commands are implemented. Smoke them against your host when ready.

```text
go build -o nest ./cmd/nest
./nest open myproject
./nest gpu --print
./nest gpu
```

You run those yourself. Layout: `cmd/nest`, `config/`, `sshx/`, `mountx/`, `openx/`, `gpux/`.

## Docs

Full user docs live under [docs/](docs/README.md): [concepts](docs/concepts.md), [setup](docs/setup.md), [CLI](docs/cli.md), [security](docs/security.md), and [runbook](docs/runbook.md).

## Principles

1. You own the shell. Nobody else runs your commands.
2. Wire first for desk use. VPN is optional for away.
3. Least privilege: SSH keys, tight firewall on the Nest link.
4. Keep project data on the host disk.

## Contributing

See [CONTRIBUTING.md](CONTRIBUTING.md) and [CODE_OF_CONDUCT.md](CODE_OF_CONDUCT.md).

## License

Copyright 2026 Ash Manvi. Apache License 2.0. See [LICENSE](LICENSE).
