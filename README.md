# FosyxInstaller

The installer of [Fosyx](https://fosyx.com): *Free Open Source, for You, for everything*.

You start the installer, choose a Proxmox host, and it sets up **Fosyx Core** on it. All other Fosyx modules are then installed from Fosyx Core.

> **Status: in development.** Not ready for production use. Only the releases of this repository are meant to be used; the `main` branch holds the source of the latest release.

## Install

The easiest way: install **Proxmox VE** from its own ISO, then run FosyxInstaller from your computer.

### Step 1: install Proxmox VE

Proxmox VE is a complete operating system, so you do not need to install Linux first.

1. Download the **Proxmox VE ISO** from [proxmox.com/downloads](https://www.proxmox.com/en/downloads).
2. Write it to a USB stick with [balenaEtcher](https://etcher.balena.io) or [Rufus](https://rufus.ie) (choose "DD image mode").
3. In the BIOS of the target machine, enable virtualisation (Intel VT-x or AMD-V), then boot from the stick.
4. Choose **Install Proxmox VE** and follow the steps: target disk, country and time zone, root password and e-mail, network (give it a fixed IP address). **The chosen disk is erased.**
5. After the reboot, open `https://<ip-address>:8006` and log in as `root`. The certificate warning is normal.

To try it in a virtual machine, enable nested virtualisation for that machine.

### Step 2: download FosyxInstaller

| System | Installer |
|---|---|
| Windows (64-bit) | [fosyxinstaller-windows-amd64.exe](https://github.com/fosyxSuite/install/releases/latest/download/fosyxinstaller-windows-amd64.exe) |
| Linux (64-bit) | [fosyxinstaller-linux-amd64](https://github.com/fosyxSuite/install/releases/latest/download/fosyxinstaller-linux-amd64) |
| macOS (Apple silicon) | [fosyxinstaller-darwin-arm64](https://github.com/fosyxSuite/install/releases/latest/download/fosyxinstaller-darwin-arm64) |
| macOS (Intel) | [fosyxinstaller-darwin-amd64](https://github.com/fosyxSuite/install/releases/latest/download/fosyxinstaller-darwin-amd64) |

Each file has a SHA-256 checksum on the [releases page](https://github.com/fosyxSuite/install/releases). It is a single command line program: no installation needed.

On Linux or macOS you can also download it from a terminal and make it executable:

```
wget https://github.com/fosyxSuite/install/releases/latest/download/fosyxinstaller-linux-amd64
chmod +x fosyxinstaller-linux-amd64
```

### Step 3: install Fosyx Core

Start the wizard. Linux:

```
./fosyxinstaller-linux-amd64 wizard
```

Windows (PowerShell, in the download folder):

```
.\fosyxinstaller-windows-amd64.exe wizard
```

The wizard asks for everything it needs; you do not have to prepare a token or pass any options. It asks for:

- the address of your Proxmox host (port `8006`);
- your Proxmox account (suggestion `root@pam`) and password, plus the code of your authenticator app if two-factor login is on;
- the node, storage and network bridge (`local-lvm` and `vmbr0` for a standard Proxmox ISO installation);
- a few settings for Fosyx Core, such as its name and administrator account.

Press Enter to accept a suggestion. Passwords are not shown while you type. The wizard creates a temporary API token with your login and removes it when it is done; your password is not stored. To try the wizard without changing anything, add `--adapter fake` before `wizard`.

> **This describes v0.1.3 and newer.** Check the version on the [releases page](https://github.com/fosyxSuite/install/releases). Older versions cannot install on a real host from the wizard alone. Two-factor methods other than authenticator codes are not supported; use an API token in `FOSYX_PVE_TOKEN` with `--token-id` instead.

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

The Community Edition is free, has all features and runs on a single host. Clustering (multiple hosts) is the only Enterprise feature and requires an agreement with Fosyx; the licence key is signed and verified offline.

## Contributing and security

See [CONTRIBUTING.md](CONTRIBUTING.md) and [SECURITY.md](SECURITY.md).

## Licence

The core is released under the [European Union Public Licence 1.2 (EUPL-1.2)](LICENSE), an OSI-approved open-source licence. Clustering (high availability and performance) is a separate Enterprise module under the Fosyx Enterprise licence; production use of it requires an agreement with Fosyx, and each version of it becomes EUPL-1.2 two years after release. See [LICENSING.md](LICENSING.md).
