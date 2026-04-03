[![CI](https://github.com/kint-pro/ws/actions/workflows/ci.yaml/badge.svg)](https://github.com/kint-pro/ws/actions/workflows/ci.yaml)
[![License](https://img.shields.io/github/license/kint-pro/ws)](LICENSE)

# ws

Isolated dev environments per branch. Combines git worktree, kint-vault, kubectl and tmux into a single command.

## Why

Switching between environments (dev, prd, feature branches) means stashing code, reloading secrets, switching cluster contexts, and setting up terminal sessions. Every switch costs context.

`ws` creates a fully isolated workspace per environment: own code state, own secrets, own cluster context, own tmux session.

## Install

```bash
brew install kint-pro/tap/ws
```

Or build from source:

```bash
git clone https://github.com/kint-pro/ws.git
cd ws && make install
```

## Quick Start

```bash
# Initialize a project
cd ~/Code/my-app
ws init

# Edit .ws.yaml to match your setup
# Open a workspace
ws open my-app dev
```

This creates a git worktree on the `develop` branch, loads secrets via kint-vault, and drops you into a tmux session.

## Commands

```
ws init                      Initialize .ws.yaml in current directory
ws open   <project> [env]    Create or attach workspace
ws close  <project> [env]    Kill session + remove worktree
ws list                      List open workspaces
ws logs   <project> [env]    Stream pod logs
ws status <project> [env]    Show pod status
ws shell  <project> [env]    Exec into pod
```

`[env]` is optional — falls back to `default_env` from `.ws.yaml`.

## Configuration

### Project: `.ws.yaml` (gitignored)

```yaml
default_env: dev

environments:
  dev:
    branch: develop
    vault_env: dev
    kube_context: dev-aks
    namespace: dev-ns
    deployment: my-app
  prd:
    branch: main
    vault_env: prd
    kube_context: prd-aks
    namespace: prd-ns
    deployment: my-app
```

### Global: `~/.config/ws/config.yaml`

```yaml
scan_dirs:
  - ~/Code
  - ~/kint
```

## Project Discovery

`ws` scans configured directories for projects matching your input — exact name, substring, or fuzzy:

```
ws open my-app       # exact match
ws open app          # substring match
ws open kdb          # fuzzy: k-int-d-ash-b-oard
```

Multiple matches prompt interactive selection with modification times.

## License

[Apache-2.0](LICENSE)
