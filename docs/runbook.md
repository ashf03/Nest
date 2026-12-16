# Runbook

Daily path once Nest is set up. Adjust names to match your config.

1. Power on the Windows host and plug in the desk link (or confirm the switch path is up).
2. Confirm the host address answers (`ping` or your usual check).
3. On the client, run `nest doctor` when the CLI exists, or `ssh nest` by hand until then.
4. Mount the projects share (`nest mount` or your manual mount).
5. Open the project you care about on the host (`nest open …` or Remote SSH into the host path).
6. Do heavy work on the host: builds, training, containers, renders.
7. If you need a GPU desktop, start the stream (`nest gpu` or Moonlight paired to the host).
8. When finished, stop the stream, unmount if you like (`nest umount`), and leave the host awake or shut it down on purpose.

If something fails, check the link and power first, then SSH, then the share, then the stream. Fix the lower layer before tuning the upper one.

See also [Setup](setup.md) and [Security](security.md).
