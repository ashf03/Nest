# Contributing to Nest

Thanks for helping improve Nest. This project is licensed under the Apache License 2.0. By submitting a contribution you agree that your work is provided under that same license, unless you state otherwise in writing and the maintainers agree.

## Before you start

Read the README so you understand what Nest is for: a client CLI and docs for using a Windows host as local compute next to your everyday machine. Changes should stay inside that scope unless you are opening an issue to discuss a larger shift.

You run every command on your own machine. Maintainers will not SSH into your host, install tools for you, or run your git workflow.

## How to propose a change

1. Fork the repository and clone your fork.
2. Create a branch with a short, descriptive name.
3. Make a focused change. Prefer one concern per pull request.
4. Update docs when behavior or setup steps change.
5. Open a pull request against the default branch and explain what you changed and why.

Keep commit messages short and clear. Prefer imperative mood, for example `feat: add nest doctor checks` or `docs: clarify smb mount steps`.

## What to avoid

Do not commit secrets, API keys, private SSH keys, `.env` files with real values, Sunshine or Moonlight credentials, or host-specific passwords. Use placeholders in examples.

Do not force-add ignored files such as a personal `plan.md`.

Do not expand the firewall or remote access docs in a way that encourages exposing Nest services directly to the public internet.

## Code and docs expectations

Match the tone of existing docs: straightforward prose, no hype, and steps a stranger can follow. Keep the CLI surface small. New commands need a clear daily-use reason and docs in `docs/cli.md` once that file exists.

If you add dependencies, say why in the pull request. Prefer the standard library when it is enough.

## Issues

Bug reports should include the client OS, host OS, how you connected (desk link or VPN), the Nest CLI version or commit if applicable, and what you expected versus what happened. Feature ideas are welcome when they fit the project goals above.

## License header

You do not need a license header on every file. The repository `LICENSE` and this guide cover contributions under Apache License 2.0. Copyright for the project is held as stated in `LICENSE` (Copyright 2026 Ash Manvi), with contributors retaining copyright in their contributions as usual under Apache-2.0.
