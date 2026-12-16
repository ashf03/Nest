# CLI

The Nest CLI runs on the client. It reads a small config file and wraps daily actions against the host. All planned commands are implemented.

## Install

From the repo root (you run this):

```text
make install
```

Or: `go install ./cmd/nest`. The binary lands in `$(go env GOPATH)/bin` (usually `~/go/bin`). Add that to your PATH, then use `nest` from anywhere:

```text
export PATH="$(go env GOPATH)/bin:$PATH"
nest version
nest init
nest doctor
```

`make uninstall` removes `$(go env GOPATH)/bin/nest`.

`doctor` checks config, identity file, TCP to the SSH port, then a BatchMode SSH echo. `status` runs a PowerShell query on the Windows host for boot time, fixed disks, and GPU names. `ssh` attaches your terminal to OpenSSH using the Nest config (extra args are passed through). `mount` / `umount` use macOS `mount_smbfs` / `umount` with `share` and `mount_point` from config (`//host/name` becomes `//user@host/name`). `open` prints the host project path under `project_root` and the matching path under `mount_point` when set. `gpu` runs `moonlight_app stream moonlight_host` (falls back to `host`); `--print` only shows the command.

## Commands

| Command | Status | Purpose |
|---------|--------|---------|
| `nest version` | works | Print the CLI version |
| `nest init` | works | Write a starter client config if one does not exist |
| `nest doctor` | works | Check config, reachability, and SSH basics |
| `nest status` | works | Show host boot time, free disk, and GPU name when available |
| `nest ssh` | works | Open a shell on the host (pass through extra SSH args) |
| `nest mount` | works | Mount the configured SMB share (macOS) |
| `nest umount` | works | Unmount the configured share (also: `unmount`) |
| `nest open <project>` | works | Resolve a project under the host projects root |
| `nest gpu` | works | Launch Moonlight (`--print` to show the command) |

## Config

Expected location on macOS and Linux:

```text
~/.config/nest/config.toml
```

Suggested fields:

```toml
host = "10.90.0.1"
user = "nest"
port = 22
identity_file = "~/.ssh/id_ed25519_nest"
share = "//10.90.0.1/nest"
mount_point = "~/nest"
project_root = "D:/nest/projects"
moonlight_app = "/Applications/Moonlight.app/Contents/MacOS/Moonlight"
moonlight_host = "10.90.0.1"
```

Do not put passwords or private keys in the repo. The config file on your machine may point at an identity file path. The key material stays outside git.

## Typical flow

1. Finish [Setup](setup.md) so `ssh nest` and the share already work by hand.
2. Build and install the CLI once it exists.
3. Run `nest init`, edit the config, then `nest doctor`.
4. Use `nest mount`, `nest open`, `nest ssh`, and `nest gpu` as needed.

If doctor fails, fix the host and link first. The CLI should report clear errors rather than invent a second networking stack.
