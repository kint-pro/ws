package config

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"gopkg.in/yaml.v3"
)

type GlobalConfig struct {
	ScanDirs []string `yaml:"scan_dirs"`
}

type Config struct {
	DefaultEnv   string                 `yaml:"default_env"`
	Environments map[string]Environment `yaml:"environments"`
	Dir          string                 `yaml:"-"`
}

type Environment struct {
	Branch      string `yaml:"branch"`
	VaultEnv    string `yaml:"vault_env"`
	KubeContext string `yaml:"kube_context"`
	Namespace   string `yaml:"namespace"`
	Deployment  string `yaml:"deployment"`
}

func LoadGlobal() (GlobalConfig, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return defaultGlobal(), nil
	}
	return loadGlobalFrom(filepath.Join(home, ".config", "ws", "config.yaml"), home)
}

func loadGlobalFrom(path, home string) (GlobalConfig, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return defaultGlobal(), nil
		}
		return GlobalConfig{}, fmt.Errorf("%s: %v", path, err)
	}
	var cfg GlobalConfig
	if err := yaml.Unmarshal(data, &cfg); err != nil {
		return GlobalConfig{}, fmt.Errorf("%s: %v", path, err)
	}
	for i, d := range cfg.ScanDirs {
		if strings.HasPrefix(d, "~/") {
			cfg.ScanDirs[i] = filepath.Join(home, d[2:])
		}
	}
	return cfg, nil
}

func defaultGlobal() GlobalConfig {
	home, _ := os.UserHomeDir()
	return GlobalConfig{
		ScanDirs: []string{
			filepath.Join(home, "Code"),
			filepath.Join(home, "kint"),
		},
	}
}

func Load(dir string) (Config, error) {
	data, err := os.ReadFile(filepath.Join(dir, ".ws.yaml"))
	if err != nil {
		return Config{}, err
	}
	var cfg Config
	if err := yaml.Unmarshal(data, &cfg); err != nil {
		return Config{}, err
	}
	cfg.Dir = dir
	branches := make(map[string]string)
	for name, env := range cfg.Environments {
		if prev, exists := branches[env.Branch]; exists {
			return Config{}, fmt.Errorf("environments %q and %q share branch %q (git worktree requires unique branches)", prev, name, env.Branch)
		}
		branches[env.Branch] = name
	}
	return cfg, nil
}
