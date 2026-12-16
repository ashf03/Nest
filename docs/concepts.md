# Concepts

Nest is a way to treat a strong Windows machine as nearby compute for the laptop you actually sit at. The Windows machine does the heavy work. Your everyday computer stays the place you type, browse, and drive the workflow. A small CLI and a few well chosen services tie those roles together so you are not juggling unrelated tools by hand every session.

## Host

The host is the Nest machine, usually a Windows laptop or desktop with the GPU, CPU, RAM, and disk you want jobs to use. It runs OpenSSH so you can open a shell and editors remotely. It can export a folder over SMB so project files live next to that hardware. When you need a full graphical GPU session, it can run a streamer such as Sunshine. Optional pieces like Docker or a CUDA toolkit also live here, because that is where the accelerators and the large disks are.

Think of the host as the workshop. Tools and materials stay in the workshop. You visit it over the network instead of moving the workshop into your lap.

## Client

The client is the machine in front of you, often a Mac, where Nest’s CLI runs. From the client you check that the host is reachable, open SSH, mount the share, jump into a project path, and start a GPU stream client such as Moonlight when you need the desktop. Your editor can also use Remote SSH so the files you edit are the host files, not a second forgotten copy.

The client is the desk and the keyboard. It does not need to match the host’s GPU or RAM. It needs a reliable path to the host and enough local resources to run the CLI, the editor, and the stream viewer.

## Link

The link is the network path between client and host. For desk use, prefer a dedicated wired path: a direct Ethernet cable, a Thunderbolt bridge, or a switch port with known multi‑gig speed. Give that path clear addresses and treat it as the default route for Nest traffic so ordinary Wi‑Fi does not silently take over and make everything feel slow.

A VPN such as Tailscale can matter later when you are away from the desk. It is a different profile with lower expectations for bitrate and latency. It should not replace the wired desk link when you are at home and can plug in.

## Projects on the host

A Nest project is a directory on the host, under a shared projects root, where source, environments, and datasets for that work live. You open and build there so compilers, containers, and GPUs read local disk instead of pulling large trees across the link on every run. The client may mount that tree for convenience, or reach it only through Remote SSH. Either way, the source of truth for heavy work is the host copy.

Keeping projects on the host is the main performance habit Nest asks of you. Small edits can feel fine over the network. Training data, build caches, and model weights should not bounce between machines as a daily routine.

## What Nest is not

Nest is not shared memory. The client cannot treat the host’s RAM as an extension of its own address space.

Nest is not a PCI or Thunderbolt device tunnel for the GPU. The GPU stays attached to the host. You use it by running processes on the host, or by streaming a host desktop to the client.

Nest is not a cloud account or a hosted GPU marketplace. It is software and documentation for machines you already control on a network you configure.

Nest is not a replacement for learning SSH, basic firewall rules, or how your share is mounted. The CLI wraps the common path. It does not remove the need for a sound host setup.

If a feature would require pretending two computers are one chassis, it is out of scope. If a feature makes the real split (client in front of you, work on the host) easier to live with, it belongs in Nest.
