# Security

Nest assumes a private desk link between machines you control. Treat the Windows host like a lab computer on that link, not like a public server on the internet.

## Baseline rules

Keep SSH on key authentication after keys work. Turn off password SSH.

Allow SSH, SMB, and Sunshine only on the Nest private interface or subnet in Windows Firewall. Do not expose those ports on a public Wi‑Fi profile.

Do not port-forward 22, SMB, or Sunshine to the public internet. If you need access away from the desk, use a VPN you understand, then SSH over that VPN.

Use a dedicated Nest user for daily SSH and shares. Elevate only when installing software.

Prefer disk encryption on the host (for example BitLocker) if the machine leaves the house or holds irreplaceable data.

## Secrets

Never commit private keys, `.env` files with real values, Sunshine passwords, or host account passwords. Example configs in the repo must use placeholders only.

## Shares

Export only the projects tree you need. Avoid sharing your entire user profile or system drive. Revoke shares you no longer use.

## Updates

Keep the host OS, GPU driver, and SSH server updated. Nest does not replace normal patching.

## Away from desk

VPN access is optional and secondary. When you enable it, keep the same least-privilege habits: keys only, no SMB on the public internet, and lower expectations for GPU stream quality.
