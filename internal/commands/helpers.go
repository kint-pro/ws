package commands

import (
	"fmt"
	"os"
	"os/exec"
	"strings"

	"github.com/kint-pro/ws/internal/config"
	"github.com/kint-pro/ws/internal/discovery"
	"github.com/kint-pro/ws/internal/output"
)

const sessionPrefix = "ws/"

func fatal(msg string) {
	output.Err(msg)
	os.Exit(1)
}

func run(name string, args ...string) (string, error) {
	cmd := exec.Command(name, args...)
	out, err := cmd.CombinedOutput()
	return strings.TrimSpace(string(out)), err
}

func runInDir(dir, name string, args ...string) (string, error) {
	cmd := exec.Command(name, args...)
	cmd.Dir = dir
	out, err := cmd.CombinedOutput()
	return strings.TrimSpace(string(out)), err
}

func runInteractive(name string, args ...string) error {
	cmd := exec.Command(name, args...)
	cmd.Stdin = os.Stdin
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	return cmd.Run()
}

func inTmux() bool {
	return os.Getenv("TMUX") != ""
}

func tmuxSessionExists(name string) bool {
	_, err := run("tmux", "has-session", "-t", name)
	return err == nil
}

func sessionName(project, env string) string {
	return fmt.Sprintf("%s%s/%s", sessionPrefix, project, env)
}

func deploymentName(envCfg config.Environment, project string) string {
	if envCfg.Deployment != "" {
		return envCfg.Deployment
	}
	return project
}

func loadGlobal() config.GlobalConfig {
	cfg, err := config.LoadGlobal()
	if err != nil {
		fatal(err.Error())
	}
	return cfg
}

func resolveProjectEnv(project, env string) (config.Config, config.Environment, string) {
	globalCfg := loadGlobal()
	dir, err := discovery.Find(project, globalCfg.ScanDirs)
	if err != nil {
		fatal(err.Error())
	}
	cfg, err := config.Load(dir)
	if err != nil {
		fatal(fmt.Sprintf("failed to load .ws.yaml: %v", err))
	}
	if env == "" {
		env = cfg.DefaultEnv
	}
	if env == "" {
		fatal("no environment specified and no default_env in .ws.yaml")
	}
	envCfg, ok := cfg.Environments[env]
	if !ok {
		fatal(fmt.Sprintf("environment %q not found in .ws.yaml", env))
	}
	return cfg, envCfg, env
}
