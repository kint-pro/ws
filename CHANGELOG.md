# Changelog

All notable changes to this project will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/),
and this project adheres to [Semantic Versioning](https://semver.org/).

## [Unreleased]

### Added
- `ws init` — initialize `.ws.yaml` in any git repository
- `ws open` — create or attach workspace (worktree + tmux session)
- `ws close` — kill session and remove worktree
- `ws list` — list open workspaces (filtered by `ws/` prefix)
- `ws logs` / `ws status` / `ws shell` — kubectl wrappers with explicit context
- Fuzzy project discovery (exact, substring, subsequence matching)
- Auto-init when opening a project without `.ws.yaml`
- Configurable scan directories via `~/.config/ws/config.yaml`
- Default environment via `default_env` in `.ws.yaml`
- Branch duplicate validation at config load time
- kint-vault integration (pull secrets on open)
- tmux nesting prevention (switch-client when already in tmux)

[Unreleased]: https://github.com/kint-pro/ws/commits/main
