package commands

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/kint-pro/ws/internal/config"
	"github.com/kint-pro/ws/internal/output"
)

func CmdOpen(project, env string) {
	cfg, envCfg, env := resolveProjectEnv(project, env)
	session := sessionName(project, env)
	wsDir := resolveWorkspace(cfg, env, envCfg)
	loadSecrets(wsDir, envCfg.VaultEnv)

	if tmuxSessionExists(session) {
		attachTmux(session)
		return
	}

	output.Ok(fmt.Sprintf("workspace %s", session))

	if inTmux() {
		run("tmux", "new-session", "-d", "-s", session, "-c", wsDir)
		runInteractive("tmux", "switch-client", "-t", session)
	} else {
		runInteractive("tmux", "new-session", "-s", session, "-c", wsDir)
	}
}

func resolveWorkspace(cfg config.Config, env string, envCfg config.Environment) string {
	parent := filepath.Dir(cfg.Dir)
	name := filepath.Base(cfg.Dir)
	worktreePath := filepath.Join(parent, name+"--"+env)

	if info, err := os.Stat(worktreePath); err == nil && info.IsDir() {
		output.Info(fmt.Sprintf("using existing worktree %s", worktreePath))
		return worktreePath
	}

	currentBranch, _ := runInDir(cfg.Dir, "git", "rev-parse", "--abbrev-ref", "HEAD")
	if currentBranch == envCfg.Branch {
		output.Info(fmt.Sprintf("using %s (already on %s)", cfg.Dir, envCfg.Branch))
		return cfg.Dir
	}

	output.Info(fmt.Sprintf("creating worktree %s on %s", worktreePath, envCfg.Branch))
	out, err := runInDir(cfg.Dir, "git", "worktree", "add", worktreePath, envCfg.Branch)
	if err != nil {
		fatal(fmt.Sprintf("git worktree add: %s", out))
	}
	return worktreePath
}

func loadSecrets(dir string, vaultEnv string) {
	if vaultEnv == "" {
		return
	}
	if _, err := os.Stat(filepath.Join(dir, ".kint-vault.yaml")); err == nil {
		output.Info("pulling secrets from vault")
		out, err := runInDir(dir, "kint-vault", "pull", "--env", vaultEnv, "--force")
		if err != nil {
			output.Warn(fmt.Sprintf("kint-vault pull: %s", out))
		}
		return
	}
	if isWorktree(dir) {
		return
	}
	if _, err := os.Stat(filepath.Join(dir, ".env")); err == nil {
		output.Info("initializing vault from .env")
		if out, err := runInDir(dir, "kint-vault", "init"); err != nil {
			output.Warn(fmt.Sprintf("kint-vault init: %s", out))
			return
		}
		if out, err := runInDir(dir, "kint-vault", "push", "--env", vaultEnv, "--yes"); err != nil {
			output.Warn(fmt.Sprintf("kint-vault push: %s", out))
		}
	}
}

func isWorktree(dir string) bool {
	info, err := os.Lstat(filepath.Join(dir, ".git"))
	if err != nil {
		return false
	}
	return !info.IsDir()
}

func attachTmux(session string) {
	output.Info(fmt.Sprintf("attaching to %s", session))
	if inTmux() {
		runInteractive("tmux", "switch-client", "-t", session)
	} else {
		runInteractive("tmux", "attach-session", "-t", session)
	}
}
