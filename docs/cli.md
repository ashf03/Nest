# CLI

The Nest CLI runs on the client. It will read a small config file and wrap the daily actions against the host. The binary is not in the repository yet. This page is the target shape so implementation and docs stay aligned.

## Commands

| Command | Purpose |
|---------|---------|
| `nest version` | Print the CLI version |
| `nest init` | Write a starter client config if one does not exist |
| `nest doctor` | Check config, reachability, and SSH basics |
| `nest status` | Show host uptime, free disk, and GPU name when available |
| `nest ssh` | Open a shell on the host (pass through extra SSH args) |
| `nest mount` | Mount the configured SMB share |
| `nest umount` | Unmount the configured share |
| `nest open <project>` | Resolve a project under the host projects root |
| `nest gpu` | Launch or print the Moonlight (or equivalent) client command |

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
