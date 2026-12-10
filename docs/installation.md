# Installation

This document describes how to install **esplogbridge** on a Linux system.

Choose one of two methods:

- [binary](#recommended-install-using-go-install) (`go install`, optionally with systemd),
- [Docker](#docker) (prebuilt image, Go is not required).

## Requirements

- Linux host
- Go ≥ 1.27.5
- Running Grafana Loki instance

## Recommended: install using `go install`

This method:

- installs a single static binary,
- does not require root,
- is easy to update.

```bash
go install github.com/Miklakapi/esplogbridge/cmd/esplogbridge@latest
```

Make sure your Go binary directory is in `$PATH`:

```bash
export PATH="$PATH:$(go env GOPATH)/bin"
```

> Note: this command affects only the current shell session.<br>
> To make the change permanent, add it to your shell configuration file<br>
> (e.g. `~/.bashrc`, `~/.zshrc`).

Verify installation:

```bash
esplogbridge --version
```

## Updating

Updating esplogbridge replaces only the binary. The configuration file is not modified.

### Update to the latest version

Re-run `go install` with the `@latest` version tag:

```bash
go install github.com/Miklakapi/esplogbridge/cmd/esplogbridge@latest
```

This downloads, builds, and installs the newest released version into the Go binary directory ($(go env GOPATH)/bin).

Verify the updated binary:

```bash
esplogbridge --help
```

### Install a specific version

To install a specific version:

```bash
go install github.com/Miklakapi/esplogbridge/cmd/esplogbridge@v1.0.2
```

## Optional: system-wide installation

For production systems, you may want the binary available system-wide.

```bash
sudo cp "$(go env GOPATH)/bin/esplogbridge" /usr/local/bin/esplogbridge
sudo chmod +x /usr/local/bin/esplogbridge
```

Verify:

```bash
which esplogbridge
sudo esplogbridge --help
```

## Docker

Images for `amd64` and `arm64` are published to GitHub Container Registry:

```
ghcr.io/miklakapi/esplogbridge
```

Create `esplogbridge.yaml` (see [`example.yaml`](../example.yaml)) and copy
[`example.compose.yaml`](../example.compose.yaml) next to it as `compose.yaml`.

Then start the container:

```bash
docker compose up -d
docker compose logs -f
```

Notes:

- `listen` must be `":5514"`, not `127.0.0.1`,
- `127.0.0.1` in `loki.url` means the container itself, use the Loki host address,
- the container runs as a non-root user, so the config file must be readable by others,
- `devices` match the source IP. If logs are missing, try `network_mode: host` instead of `ports`,
- for a private CA, uncomment the certificate lines in the compose file.

### Updating

```bash
docker compose pull
docker compose up -d
```

To stay on a specific version, replace `latest` with e.g. `1.2.0`.
