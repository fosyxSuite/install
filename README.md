# FosyxInstaller

The installer of [Fosyx](https://fosyx.com): *Free Open Source, for You, for everything*.

You start the installer, choose a Proxmox host, and it sets up **Fosyx Core** on it. All other Fosyx modules are then installed from Fosyx Core.

> **Status: in development.** Not ready for production use. Only the releases of this repository are meant to be used; the `main` branch holds the source of the latest release.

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
