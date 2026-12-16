# Begin on Windows (Nest host)

Do this on the Windows machine first. Push/pull the Nest repo if you want the docs there; the host does not need the Go CLI. The CLI runs on your Mac.

Use your own names and addresses where the examples say `nest` / `10.90.0.1`.

## 1. Plug the desk link

Connect Windows to the Mac with your fast cable or switch. Prefer this over Wi‑Fi for Nest.

On Windows: Settings → Network → your Ethernet/Thunderbolt adapter → set a manual IPv4 address, for example:

- IP: `10.90.0.1`
- Subnet: `255.255.255.0`
- Gateway: leave blank if it is a direct cable

On the Mac you will later use `10.90.0.2` on the matching interface. For now, from Windows you only need that address set.

## 2. Stay awake

Settings → System → Power:

- While plugged in: screen can turn off; sleep should be **Never** (or long enough that Nest does not die mid-job).
- If this is a laptop on a dock: lid close should not sleep the PC while plugged in.

## 3. User account

Create a Windows user you will use for SSH and the share (example name: `nest`). Give it a strong password. You can use your existing account if you prefer; just remember the username.

## 4. OpenSSH Server

In PowerShell **as Administrator**:

```powershell
Add-WindowsCapability -Online -Name OpenSSH.Server~~~~0.0.1.0
Start-Service sshd
Set-Service -Name sshd -StartupType Automatic
```

Confirm the service is running:

```powershell
Get-Service sshd
```

Firewall: allow OpenSSH on the private Nest profile. Windows usually adds a rule when the capability installs. Prefer that it applies to Private networks, not Public Wi‑Fi.

## 5. SSH key from the Mac (do this after Mac can ping Windows)

On the **Mac** (once the link works):

```text
ssh-keygen -t ed25519 -f ~/.ssh/id_ed25519_nest -C nest
ssh-copy-id -i ~/.ssh/id_ed25519_nest.pub nest@10.90.0.1
```

If `ssh-copy-id` is missing, append the public key on Windows to:

```text
C:\Users\<username>\.ssh\authorized_keys
```

Create that folder/file if needed. Then on the Mac:

```text
ssh -i ~/.ssh/id_ed25519_nest nest@10.90.0.1
```

When that works without a password, you can tighten the server later (disable password SSH) if you want.

## 6. Project folder + SMB share

On Windows, create something like:

```text
D:\nest\projects
```

(Use `C:\nest\projects` if you have no D: drive.)

Share it:

1. Right‑click the folder → Properties → Sharing → Advanced Sharing.
2. Share name example: `nest`.
3. Permissions: your Nest user, Change/Read as you prefer (Change is usual for projects).

Note the UNC path mentally: `\\10.90.0.1\nest` (that becomes `share = "//10.90.0.1/nest"` in Nest config on the Mac).

## 7. Firewall for SMB (private link only)

Allow File and Printer Sharing on the **Private** profile for the Nest adapter, or add rules only for the Nest subnet. Do not expose SMB to the public internet.

## 8. Optional: Sunshine for GPU desktop

Install Sunshine on Windows, bind/listen on `10.90.0.1` if it asks, set a strong password, allow its ports on the private profile. Pair Moonlight later from the Mac. Skip this until SSH and the share work.

## 9. Optional: GPU tools

Install only what you need (GPU driver is enough at first; CUDA/PyTorch/Docker later). Nest does not install these for you.

## Stop when

From another machine on the link you can:

1. Ping `10.90.0.1`
2. `ssh` in with your key
3. See the SMB share

Then go back to the Mac and follow the client half in [setup.md](setup.md) / [runbook.md](runbook.md): `make install`, `nest init`, edit config, `nest doctor`.
