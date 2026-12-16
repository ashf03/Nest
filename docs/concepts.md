# Concepts

Nest treats a strong Windows machine as nearby compute for the computer you actually use day to day. Heavy jobs such as GPU work, large builds, and big datasets run on the Windows box. Your Mac or other client stays the place you type, edit, and drive the workflow. The Nest CLI is meant to wrap the common steps so you are not stitching SSH, mounts, and a stream client together by hand every session.

## Host

The host is the Nest machine. It has the GPU, CPU, RAM, and disk you want jobs to use. It runs OpenSSH for shells and remote editors. It can export a projects folder over SMB. When you need a full graphical GPU session, it can run a streamer such as Sunshine. Optional tools like Docker or a CUDA toolkit live here as well, because that is where the accelerators and large disks are.

The host is the workshop. Tools and materials stay there. You reach it over the network instead of pretending it lives inside your laptop.

## Client

The client is the machine in front of you. Nest’s CLI runs here. From the client you check that the host is reachable, open SSH, mount the share, open a project path, and start a GPU stream viewer such as Moonlight when you need a desktop. Your editor can use Remote SSH so the files you edit are the host files.

The client does not need to match the host’s GPU or RAM. It needs a reliable path to the host and enough local resources for the CLI, the editor, and the stream viewer.

## Link

The link is the network path between client and host. For desk use, prefer a dedicated wired path: a direct Ethernet cable, a Thunderbolt bridge, or a switch port with known multi‑gig speed. Give that path clear addresses and prefer it for Nest traffic so ordinary Wi‑Fi does not silently take over.

A VPN such as Tailscale can help when you are away from the desk. Expect lower bitrate and higher latency. It should not replace the wired desk link when you can plug in.

## Projects on the host

A Nest project is a directory on the host under a shared projects root. Source, environments, and datasets for that work live there so compilers, containers, and GPUs read local disk. The client may mount that tree or reach it only through Remote SSH. Either way, the source of truth for heavy work is the host copy.

Small edits can feel fine over the network. Training data, build caches, and model weights should not bounce between machines as a daily routine.

## What Nest is not

Nest is not shared memory. The client cannot treat the host’s RAM as part of its own address space.

Nest is not a PCI or Thunderbolt tunnel for the GPU. The GPU stays on the host. You use it by running processes there, or by streaming a host desktop to the client.

Nest is not a cloud GPU service. It is software and documentation for machines you already control.

Nest is not a substitute for basic SSH, firewall, and share setup. The CLI wraps the common path. It does not remove the need for a sound host.

If a feature would require pretending two computers are one chassis, it is out of scope. If it makes the real split easier to live with, it belongs in Nest.
