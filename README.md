# go-kubecontext-switcher

<div align="center">
    <img src="assets/img/header.svg" alt="kube-tools — kubecontext-switcher">

[![License: MIT](https://img.shields.io/badge/license-MIT-blue?style=flat-square)](LICENSE) [![Release](https://img.shields.io/github/v/release/mrtoadie/go-kubecontext-switcher?include_prereleases&style=flat-square&logo=github&logoColor=white)](https://github.com/mrtoadie/go-kubecontext-switcher/releases) ![Platform](https://img.shields.io/badge/platform-linux%20amd64%20%7C%20arm64-blue?style=flat-square&logo=linux&logoColor=white) [![Downloads](https://img.shields.io/github/downloads/mrtoadie/go-kubecontext-switcher/total?style=flat-square&logo=github&logoColor=white)](https://github.com/mrtoadie/go-kubecontext-switcher/releases) [![AUR](https://img.shields.io/aur/version/kubecontext?style=flat-square&logo=AUR&logoColor=white)](https://aur.archlinux.org/packages/kubecontext) [![Last release](https://img.shields.io/endpoint?url=https%3A%2F%2Fraw.githubusercontent.com%2Fmrtoadie%2Fgo-kubecontext-switcher%2Fbadges%2Fbadge.json&style=flat-square&logo=github)](https://github.com/mrtoadie/go-kubecontext-switcher/releases)

</div>

**Interactive Kubernetes context switcher for the terminal.**

Lists every context from your kubeconfig, probes the API servers in parallel,
lets you fuzzy-filter with `/`, and writes the choice back exactly like
`kubectl config use-context` does.

<img src="assets/img/kubecontext-switcher.gif">

## Why

Nothing wrong with `kubectl config use-context` — but with more than a
handful of contexts (homelab, test cluster, minikube), tab-completion gets
tedious. This tool gives you a filterable list in the same keystroke, shows
which cluster and user each context points to, flags dead clusters _before_
you switch to them, and refuses to touch your kubeconfig when you bail out.
Useful companion to [k9s](https://github.com/derailed/k9s) and friends.

## Features

- **Parallel health check** — every context's API server is probed
  concurrently before the picker opens (worst case: one timeout in total,
  not one per context):
  - `●` green — cluster reachable
  - `○` red — server URL known, but unreachable
  - `?` blue — no resolvable server URL for this context
- Interactive context picker with type-ahead filtering (press `/`),
  filter matches context, cluster **and** user names
- Shows cluster and user for every context, marks the current one
- Persists the change via `clientcmd`, honoring multi-file `$KUBECONFIG`
- Non-interactive modes for scripting: `-list`, `-current`, `-json`
- Short flags: `-l` for `-list`, `-c` for `-current`, `-j` for `-json`,
  `-v` for `-version`
- Clean abort with `Ctrl+C` — leaves your kubeconfig untouched
- Single static binary, no runtime dependencies
- Styled after the [go-velero-manager](https://github.com/mrtoadie/go-velero-manager)
  family look (custom huh theme in `internal/theme`)

## Requirements

- Linux (amd64 or arm64) — one static binary, no runtime dependencies
- A kubeconfig with at least one context, at the default path or via `$KUBECONFIG`
- Network reachability to the API servers only for the health probe —
  a dead cluster is shown as unreachable, never as a blocker

## Install

### Arch Linux (AUR)

```bash
yay -S kubecontext    # or: paru -S kubecontext
```

### Prebuilt binaries

Download a binary for your platform from the
[releases page](https://github.com/mrtoadie/go-kubecontext-switcher/releases)
(linux/amd64 and linux/arm64):

```bash
chmod +x kubecontext-linux-arm64
sudo mv kubecontext-linux-arm64 /usr/local/bin/kubecontext
```

### Via go install

```bash
go install github.com/mrtoadie/go-kubecontext-switcher@latest
```

The binary lands as $(go env GOPATH)/bin/go-kubecontext-switcher — note the full module name, not kubecontext. Either symlink or rename it:

```bash
ln -s "$(go env GOPATH)/bin/go-kubecontext-switcher" ~/.local/bin/kubecontext
```

Make sure $(go env GOPATH)/bin is on your PATH:

```bash
export PATH="$PATH:$(go env GOPATH)/bin"
```

### From source

```bash
git clone https://github.com/mrtoadie/go-kubecontext-switcher
cd go-kubecontext-switcher
make build             # CGO_ENABLED=0, static, UPX-packed
make build COMPRESS=0  # uncompressed, for debugging
```

## Usage

```text
kubecontext            interactive context switcher with health check
kubecontext -list      print all contexts, current one marked with ->
kubecontext -current   print the currently active context
kubecontext -json      print all contexts as JSON
kubecontext -version   print version

shortcuts: -l (list), -c (current), -j (json), -v (version)
```

Keys inside the picker: `/` toggles filtering, `j`/`k` or arrow keys
navigate, `Enter` confirms, `Esc`/`Ctrl+C` aborts without changes.

`-timeout` adjusts the per-context health check duration (default `800ms`,
interactive mode only):

```bash
kubecontext -timeout 2s    # patient check, e.g. behind a slow VPN
```

Example — pipe-friendly scripting:

```bash
# Current context in a shell prompt or tmux status bar
echo "$(kubecontext -c)"

# List all contexts and grep for the homelab
kubecontext -l | grep winterfell

# Machine-readable: jump to the currently active context
kubecontext -j | jq '.[] | select(.current)'
```

The JSON structure is stable — a struct with fixed field order:

```json
[
  {
    "name": "minikube",
    "cluster": "minikube",
    "user": "minikube",
    "current": false
  }
]
```

## Tested on

Developed on **Arch Linux** with **k3s** and **minikube** as reference environments.

| Platform                                                                                                                       | Notes                                    |
| ------------------------------------------------------------------------------------------------------------------------------ | ---------------------------------------- |
| ![Arch Linux](https://img.shields.io/badge/Arch%20Linux-1793D1?style=flat-square&logo=archlinux&logoColor=white)               | Primary development environment (x86_64) |
| ![minikube](https://img.shields.io/badge/minikube-326CE5?style=flat-square&logo=kubernetes&logoColor=white)                    | Local single-node testing                |
| ![k3s](https://img.shields.io/badge/k3s-FFC61C?style=flat-square&logo=k3s&logoColor=black)                                     | Multi-node Raspberry Pi 4 cluster        |
| ![Raspberry Pi OS](https://img.shields.io/badge/Raspberry%20Pi%20OS-A22846?style=flat-square&logo=raspberrypi&logoColor=white) | ARM64                                    |

## Data Handling & Cluster Safety

Almost everything stays on your machine:

- **Read-only cluster access** — reading available contexts requires
  nothing more than your local kubeconfig. It never touches the
  cluster API at all.
- **One honest exception** — switching a context obviously means
  writing to your kubeconfig. The only thing this tool modifies is
  the `current-context` field of your local file: nothing else, and
  definitely nothing remote. No telemetry, no analytics, no
  phone-home, no cloud.

## Part of the family

[![kube-tools](https://img.shields.io/badge/kube--tools-collection-58a6ff?style=flat-square)](https://mrtoadie.github.io/kube-tools/)

[![clustercheck](https://img.shields.io/badge/go--clustercheck-readiness%20audit-58a6ff?style=flat-square)](https://github.com/mrtoadie/go-clustercheck)
[![kubediff](https://img.shields.io/badge/go--kubediff-snapshot%20diff-58a6ff?style=flat-square)](https://github.com/mrtoadie/go-kubediff)
[![kubecontext-switcher](https://img.shields.io/badge/go--kubecontext-context%20switcher-58a6ff?style=flat-square)](https://github.com/mrtoadie/go-kubecontext-switcher)
[![velero-manager](https://img.shields.io/badge/go--velero--manager-backup%20tui-58a6ff?style=flat-square)](https://github.com/mrtoadie/go-velero-manager)

More at [mrtoadie.github.io](https://mrtoadie.github.io)

## License

MIT — see [LICENSE](LICENSE).
