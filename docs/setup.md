# Setup

This guide prepares a Windows host and a Unix client (macOS is the first target) so Nest can use SSH, a project share, and optional GPU streaming over a private desk link. Replace example addresses with yours. You run every step.

## 1. Desk link

Connect host and client with the fastest stable path you have (direct Ethernet, Thunderbolt bridge, or a known-fast switch). Avoid relying on casual Wi‑Fi for desk work.

Pick a small private subnet used only for this link, for example:

| Machine | Example address |
|---------|-----------------|
| Host (Windows) | `10.90.0.1` |
| Client (Mac) | `10.90.0.2` |

Confirm ping both ways. Optionally measure throughput with a tool you trust. Note the real speed somewhere for yourself when you tune Moonlight later.

## 2. Windows host baseline

Update Windows, the GPU driver, and the NIC driver, then reboot.

Create a dedicated user for Nest day to day work. Prefer a normal user for SSH and shares. Use an administrator account only when installing software.

Set power options so the machine does not sleep while plugged in. If you close the lid on a docked laptop, configure lid close so the session keeps running.

## 3. OpenSSH on the host

Install and enable the Windows OpenSSH Server feature. Set the service to start automatically. Confirm you can reach TCP port 22 on the Nest link address from the client.

On the client, create an ed25519 key used only for Nest and install the public key on the host for your Nest user. After key login works, disable password authentication for SSH.

Add a client SSH config entry such as:

```text
Host nest
  HostName 10.90.0.1
  User nest
  IdentityFile ~/.ssh/id_ed25519_nest
```

Confirm `ssh nest` opens a shell.

## 4. Firewall

On the host, allow SSH (and later SMB and Sunshine ports) on the Nest private interface or subnet only. Do not open those services to random public Wi‑Fi profiles. See [Security](security.md).

## 5. Project storage

On the host, create a projects root, for example `D:\nest\projects`, and share it over SMB for the Nest user only. One directory per project under that root keeps layout boring and predictable.

On the client, mount the share (Finder, `mount_smbfs`, or an automount you maintain). Confirm create, read, and delete. Large project data should stay on the host disk even when the share is mounted for convenience.

## 6. GPU desktop stream (optional)

Install Sunshine on the host and bind it to the Nest link address. Set a strong password or PIN. Allow Sunshine’s ports only on the Nest firewall profile.

Install Moonlight on the client, pair with the host, and tune bitrate for your measured link. Use this path when you need a full GPU GUI. Headless jobs can stay on SSH alone.

## 7. Headless compute (optional)

Install only the GPU or build tooling you actually use (CUDA, PyTorch, Docker with GPU support, and so on). Run a small smoke job over SSH. Keep virtual environments and datasets under the host projects root.

## 8. Away from desk (optional)

After the desk path is solid, you may add Tailscale or WireGuard for travel. Keep desk traffic on the wire when you are home. Expect the stream bitrate to drop over VPN.

When the Nest CLI exists, point its config at the same host, user, key, share, and mount you set up here. Until then, SSH config and a manual mount are enough to work.
