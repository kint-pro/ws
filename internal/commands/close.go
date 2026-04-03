package commands

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/kint-pro/ws/internal/config"
	"github.com/kint-pro/ws/internal/discovery"
	"github.com/kint-pro/ws/internal/output"
)

func CmdClose(project, env string) {
	globalCfg := loadGlobal()

	var cfg config.Config
	dir, _ := discovery.Find(project, globalCfg.ScanDirs)
	if dir != "" {
		cfg, _ = config.Load(dir)
	}

	if env == "" {
		env = cfg.DefaultEnv
	}
	if env == "" {
		fatal("no environment specified and no default_env in .ws.yaml")
	}

	session := sessionName(project, env)

	if tmuxSessionExists(session) {
		out, err := run("tmux", "kill-session", "-t", session)
		if err != nil {
			fatal(fmt.Sprintf("tmux kill-session: %s", out))
		}
		output.Ok(fmt.Sprintf("killed session %s", session))
	} else {
		output.Info(fmt.Sprintf("no session %s", session))
	}

	if cfg.Dir == "" {
		return
	}
	envCfg, ok := cfg.Environments[env]
	if !ok {
		return
	}

	parent := filepath.Dir(cfg.Dir)
	name := filepath.Base(cfg.Dir)
	worktreePath := filepath.Join(parent, name+"--"+env)

	currentBranch, _ := runInDir(cfg.Dir, "git", "rev-parse", "--abbrev-ref", "HEAD")
	if currentBranch == envCfg.Branch {
		return
	}

	if _, err := os.Stat(worktreePath); err != nil {
		return
	}

	out, err := runInDir(cfg.Dir, "git", "worktree", "remove", worktreePath)
	if err != nil {
		output.Warn(fmt.Sprintf("worktree not removed: %s", out))
		return
	}
	output.Ok(fmt.Sprintf("removed worktree %s", worktreePath))
}
