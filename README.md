# go-kubecontext-switcher

[![Go Version](https://img.shields.io/badge/go-%3E%3D1.21-00ADD8.svg)](https://go.dev/)
[![Go Report Card](https://goreportcard.com/badge/github.com/mrtoadie/go-kubecontext-switcher)](https://goreportcard.com/report/github.com/mrtoadie/go-kubecontext-switcher)
[![License: MIT](https://img.shields.io/badge/license-MIT-blue.svg)](LICENSE)
[![Release](https://img.shields.io/github/v/release/mrtoadie/go-kubecontext-switcher?include_prereleases)](https://github.com/mrtoadie/go-kubecontext-switcher/releases)
[![Downloads](https://img.shields.io/github/downloads/mrtoadie/go-kubecontext-switcher/total)](https://github.com/mrtoadie/go-kubecontext-switcher/releases)
[![CI Status](https://img.shields.io/github/actions/workflow/status/mrtoadie/go-kubecontext-switcher/release.yml?label=release)](https://github.com/mrtoadie/go-kubecontext-switcher/actions)

A fast, interactive Kubernetes context switcher for the terminal — built with
[Charm huh](https://github.com/charmbracelet/huh). It lists all contexts from
your kubeconfig, lets you fuzzy-filter with `/`, and writes the selection back
exactly like `kubectl config use-context` does.

## Features

- Interactive context picker with type-ahead filtering (press `/`)
- Shows cluster and user for every context, marks the current one
- Persists the change via `clientcmd`, honoring multi-file `$KUBECONFIG`
- Non-interactive modes for scripting: `-list` and `-current`
- Clean abort with `Ctrl+C` — leaves your kubeconfig untouched
- Single static binary, no runtime dependencies

## Install

Download a prebuilt binary for your platform from the
[releases page](https://github.com/mrtoadie/go-kubecontext-switcher/releases)
(linux/amd64 and linux/arm64):

```bash
chmod +x kubecontext-linux-arm64
sudo mv kubecontext-linux-arm64 /usr/local/bin/kubecontext
```

Or build from source:

```bash
git clone https://github.com/mrtoadie/go-kubecontext-switcher
cd go-kubecontext-switcher
make build          # CGO_ENABLED=0, static, UPX-packed
make build COMPRESS=0  # uncompressed, for debugging
```

## Usage

```text
kubecontext            interactive context switcher
kubecontext -list      print all contexts, current one marked with ->
kubecontext -current   print the currently active context
kubecontext -version   print version
```

Keys inside the picker: `/` toggles filtering, `j`/`k` or arrow keys
navigate, `Enter` confirms, `Esc`/`Ctrl+C` aborts without changes.

Tested on:

- Arch Linux (x86_64)
- Raspberry Pi OS (ARM64)

## Why not just kubectl?

Nothing wrong with `kubectl config use-context` — but with more than a
handful of contexts (homelab, test cluster, minikube), tab-completion gets
tedious. This tool gives you a filterable list in the same keystroke, shows
which cluster and user each context points to, and refuses to touch your
kubeconfig when you bail out. Useful companion to
[k9s](https://github.com/derailed/k9s) and friends.

## License

MIT — see [LICENSE](LICENSE).
