# Runbook

Daily path once Nest is set up. Adjust names to match your config.

1. Power on the Windows host and plug in the desk link (or confirm the switch path is up).
2. Confirm the host address answers (`ping` or your usual check).
3. On the client, run `nest doctor` (install with `make install` so `nest` is on your PATH).
4. Mount the projects share with `nest mount`.
5. Resolve the project with `nest open …`, then work over `nest ssh` or Remote SSH into the host path.
6. Do heavy work on the host: builds, training, containers, renders.
7. If you need a GPU desktop, run `nest gpu` (Moonlight must already be paired).
8. When finished, stop the stream, run `nest umount` if you like, and leave the host awake or shut it down on purpose.

If something fails, check the link and power first, then SSH, then the share, then the stream. Fix the lower layer before tuning the upper one.

See also [Setup](setup.md) and [Security](security.md).
