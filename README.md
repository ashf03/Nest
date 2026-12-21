# Nest

Nest is a small open source CLI for using a powerful Windows machine as local compute next to your Mac. You keep the keyboard on the Mac. Heavy work runs on the Windows host over a dedicated Ethernet cable.

Nest wraps SSH, optional SMB mounts, dual project disks, and optional GPU streaming. It does not share RAM or tunnel a GPU over PCI. Processes run on the host. You drive them from the client.

## Install

Needs Go 1.22+. From the repo root:

```text
make install
export PATH="$(go env GOPATH)/bin:$PATH"
nest version
```

Add the PATH line to `~/.zshrc` if `nest` is not found. `make uninstall` removes the binary.

## Daily use

```text
nest              # reconnect: SSH check, mount, last project
nest go           # SSH into the last project
nest use c        # C:\nest\projects  share nest
nest use e        # E:\nest\projects  share nest2
nest open myproj  # remember a project
nest ssh          # plain shell on Windows
nest azure up     # create or start the Azure GPU VM
nest azure ssh    # shell on that VM
nest azure stop   # deallocate when you are done
```

`nest ssh` opens the Windows default shell, usually CMD. Run `powershell` if you want Unix-like commands.

First time setup is in [docs/documentation/](docs/documentation/index.html). After a Windows restart, if SSH times out but ping works, set Ethernet back to Private. See [Troubleshooting](docs/documentation/troubleshooting/index.html).

## Docs

Static docs live under `docs/` in the same shape as a GitHub Pages site: [documentation](docs/documentation/index.html), [changelog](docs/changelog/index.html). Open `docs/index.html` locally, or point Pages at `/docs`.

## Principles

1. You own the shell. Nobody else runs your commands.
2. Wire first for desk use. VPN is optional for away.
3. Keep SSH and shares limited to the Nest link.
4. Keep project data on the host disks.

## Contributing

See [CONTRIBUTING.md](CONTRIBUTING.md) and [CODE_OF_CONDUCT.md](CODE_OF_CONDUCT.md).

## License

Copyright 2026 Ash Manvi. Apache License 2.0. See [LICENSE](LICENSE).
