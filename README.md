# FosyxInstaller

The installer of [Fosyx](https://fosyx.com): *Free Open Source, for You, for everything*.

You start the installer, choose a Proxmox host, and it sets up **Fosyx Core** on it. All other Fosyx modules are then installed from Fosyx Core.

> **Status: in development.** Not ready for production use. Only the releases of this repository are meant to be used; the `main` branch holds the source of the latest release.

## Requirements

> **Not yet verified:** installing on a real Proxmox host is new and has not been tested end to end. Use a test host.

**Proxmox host**

- Proxmox VE 8.0 or newer
- Free for the Core container: 2 CPU cores, 4 GB memory and 20 GB disk
- Storage for containers and a network bridge (for example `vmbr0`)
- Internet access, to download the container template and packages
- An administrator account (for example `root@pam`) and its password

**The computer running the installer**

- Windows or Linux (64-bit), or macOS
- Network access to the Proxmox host (port 8006)
- Internet access to GitHub, to download Fosyx Core

**To decide before you start:** a name for the container, DHCP or a fixed IP address with gateway, and an administrator password for Fosyx Core (or let the installer generate one).

## Download

| System | Installer |
|---|---|
| Windows (64-bit) | [fosyxinstaller-windows-amd64.exe](https://github.com/fosyxSuite/install/releases/latest/download/fosyxinstaller-windows-amd64.exe) |
| Linux (64-bit) | [fosyxinstaller-linux-amd64](https://github.com/fosyxSuite/install/releases/latest/download/fosyxinstaller-linux-amd64) |
| macOS (Apple silicon) | [fosyxinstaller-darwin-arm64](https://github.com/fosyxSuite/install/releases/latest/download/fosyxinstaller-darwin-arm64) |
| macOS (Intel) | [fosyxinstaller-darwin-amd64](https://github.com/fosyxSuite/install/releases/latest/download/fosyxinstaller-darwin-amd64) |

Each file has a SHA-256 checksum on the [releases page](https://github.com/fosyxSuite/install/releases). This is a command line program: start it from a terminal.

## Install

Check the [requirements](#requirements) first, then start the wizard. It asks for everything it needs.

**Linux**

```
wget https://github.com/fosyxSuite/install/releases/latest/download/fosyxinstaller-linux-amd64
chmod +x fosyxinstaller-linux-amd64
./fosyxinstaller-linux-amd64 wizard
```

**Windows (PowerShell)**: download the file from the table above, then run in that folder:

```
.osyxinstaller-windows-amd64.exe wizard
```

> Known problem in v0.1.2: on Windows the wizard stops with a message that it needs a terminal. Use the Linux version until this is fixed.

**macOS**: use `darwin-arm64` (Apple silicon) or `darwin-amd64` (Intel), make it executable with `chmod +x` and run it with `wizard`.

To try it without changing anything: add `--adapter fake` before `wizard`.

## Older versions

Every release stays available on the [releases page](https://github.com/fosyxSuite/install/releases), with its installers and source code. Replace `v0.1.0` below with the version you want.

**Clone one version**

```
git clone --branch v0.1.0 https://github.com/fosyxSuite/install.git
cd install
git switch -c my-version
```

Git reports a "detached HEAD" after cloning a version; the last command gives you your own branch.

**Fork and start from one version**

1. Click **Fork** at the top of this page.
2. Clone your fork and create a branch from the version you want (replace `YOUR-NAME`):

```
git clone https://github.com/YOUR-NAME/install.git
cd install
git remote add upstream https://github.com/fosyxSuite/install.git
git fetch upstream --tags
git switch -c my-version v0.1.0
git push -u origin my-version
```

**Without git:** on the releases page, download **Source code (zip)** of the version.

## What it does

- Command line tool (Go, one binary) with an interactive wizard and a non-interactive mode
- Checks the host up front and shows a dry run before anything changes
- Resumes where it stopped after a failure
- Never writes tokens, passwords or SSH keys to logs or output

Planned after the first version: installing Proxmox itself, multiple hosts, updating Core and offline installation.

## Build

Requires Go 1.22 or newer.

```
go build -o fosyx-installer ./cmd/app
go test ./...
```

## Editions

The Community Edition is free, has all features and runs on a single host. An Enterprise licence key is optional and only adds clustering (multiple hosts).

## Contributing and security

See [CONTRIBUTING.md](CONTRIBUTING.md) and [SECURITY.md](SECURITY.md).

## Licence

[Apache License 2.0](LICENSE)
