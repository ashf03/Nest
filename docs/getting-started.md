# Getting started with Nest

Do the steps in order. Windows first, then Mac. You run every command yourself.

Replace examples with your real values:

| Thing | Example used below |
|-------|--------------------|
| Windows Nest IP | `10.90.0.1` |
| Mac IP on same link | `10.90.0.2` |
| Windows username | `nest` |
| SMB share name | `nest` |
| Projects folder | `D:\nest\projects` |

If you have no `D:` drive, use `C:\nest\projects` everywhere instead.

---

## Part A — Windows host

### A1. Physical link

1. Connect the Windows PC to the Mac with your fast cable or switch (Ethernet / Thunderbolt bridge). Prefer this over Wi‑Fi.
2. On Windows open **Settings → Network & internet →** your Ethernet (or Thunderbolt) adapter → **Edit IP assignment → Manual → IPv4**.
3. Set:
   - IP address: `10.90.0.1`
   - Subnet mask: `255.255.255.0`
   - Gateway: leave empty if this is a direct cable between the two machines
4. Save.

### A2. Power so Nest stays up

1. **Settings → System → Power** (and related lid settings on a laptop).
2. While **plugged in**: set **Sleep** to **Never** (screen off is fine).
3. If it is a laptop on a dock: set **lid close** so it does **not** sleep while plugged in.

### A3. Windows user

1. Use an existing local account, or create one (example name: `nest`).
2. Give it a strong password. You will need this username for SSH and the share.

### A4. Install and start OpenSSH Server

1. Open **PowerShell as Administrator**.
2. Run:

```powershell
Add-WindowsCapability -Online -Name OpenSSH.Server~~~~0.0.1.0
Start-Service sshd
Set-Service -Name sshd -StartupType Automatic
Get-Service sshd
```

3. Confirm `Status` is `Running`.
4. Check firewall: **Windows Security → Firewall → Allow an app** (or Inbound rules). Ensure **OpenSSH SSH Server** is allowed on **Private** networks.

### A5. Project folder and SMB share

1. Create the folder, for example `D:\nest\projects` (include any parent folders you need).
2. Right‑click that folder → **Properties → Sharing → Advanced Sharing**.
3. Check **Share this folder**.
4. Share name: `nest`.
5. **Permissions**: add your Nest user and allow **Change** (and Read).
6. Apply / OK.
7. Remember:
   - Folder on disk: `D:\nest\projects`
   - Share from the Mac: `//10.90.0.1/nest`

### A6. Allow file sharing on the private link

1. **Settings → Network & internet**: set this Nest Ethernet connection to **Private**.
2. **Windows Security → Firewall → Advanced settings** (or Network profile sharing options): turn on **File and printer sharing** for the **Private** profile.
3. Do not expose SMB to Public Wi‑Fi or the open internet.

### A7. Windows side checkpoint

On Windows you should now have:

- IP `10.90.0.1` on the desk link
- `sshd` running
- Folder shared as `nest`
- Network profile Private for that link

Leave Windows on and plugged in. Move to the Mac.

---

## Part B — Mac client

### B1. Mac address on the same link

1. Connect the same cable/switch path.
2. **System Settings → Network →** the matching interface → Configure IP **Manually**:
   - IP: `10.90.0.2`
   - Subnet mask: `255.255.255.0`
3. In Terminal:

```text
ping -c 3 10.90.0.1
```

4. You must see replies before continuing. If not, fix the cable, IPs, and network profile first.

### B2. SSH key and first login

1. Create a key used only for Nest:

```text
ssh-keygen -t ed25519 -f ~/.ssh/id_ed25519_nest -C nest
```

2. Copy the public key to Windows (password once):

```text
ssh-copy-id -i ~/.ssh/id_ed25519_nest.pub nest@10.90.0.1
```

If `ssh-copy-id` is missing, open `~/.ssh/id_ed25519_nest.pub` on the Mac, copy its one line, and on Windows put that line in:

```text
C:\Users\nest\.ssh\authorized_keys
```

(Create `.ssh` if needed. Use your real Windows username in the path.)

3. Test:

```text
ssh -i ~/.ssh/id_ed25519_nest nest@10.90.0.1
```

4. You should get a shell with **no password**. Type `exit` when done.

5. Optional convenience — add to `~/.ssh/config`:

```text
Host nest
  HostName 10.90.0.1
  User nest
  IdentityFile ~/.ssh/id_ed25519_nest
```

Then `ssh nest` works the same way.

### B3. Install the Nest CLI

1. Clone or pull this repo on the Mac if you have not already.
2. From the repo root:

```text
make install
```

3. Ensure Go’s bin dir is on your PATH. In `~/.zshrc`:

```text
export PATH="$(go env GOPATH)/bin:$PATH"
```

4. Open a **new** terminal, then:

```text
nest version
```

### B4. Nest config

1. Create the config file:

```text
nest init
```

2. Edit `~/.config/nest/config.toml` so it matches your setup, for example:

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

3. Save the file.

### B5. Verify with Nest

Run in order:

```text
nest doctor
nest status
nest ssh
```

Inside `nest ssh`, confirm you can see your projects folder, then `exit`.

```text
nest mount
nest open some-project-name
nest umount
```

`nest open` only prints paths until that project folder exists under `D:\nest\projects` on Windows. Create a test folder there if you want.

### B6. GPU stream (optional, after SSH works)

1. On Windows: install **Sunshine**, set a strong password, keep it on the private link.
2. On Mac: install **Moonlight**, pair with the host.
3. Then:

```text
nest gpu --print
nest gpu
```

---

## Daily use (after setup)

```text
nest doctor
nest mount
nest open myproject
nest ssh
nest gpu
nest umount
```

More detail: [windows-start.md](windows-start.md), [setup.md](setup.md), [cli.md](cli.md), [security.md](security.md), [runbook.md](runbook.md).
