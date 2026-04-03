package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLoad(t *testing.T) {
	dir := t.TempDir()
	os.WriteFile(filepath.Join(dir, ".ws.yaml"), []byte(`default_env: dev
environments:
  dev:
    branch: develop
    vault_env: dev
    kube_context: dev-aks
    namespace: dev-ns
    deployment: my-app
  prd:
    branch: main
`), 0644)

	cfg, err := Load(dir)
	if err != nil {
		t.Fatal(err)
	}
	if cfg.DefaultEnv != "dev" {
		t.Errorf("DefaultEnv = %q, want %q", cfg.DefaultEnv, "dev")
	}
	if cfg.Dir != dir {
		t.Errorf("Dir = %q, want %q", cfg.Dir, dir)
	}
	if len(cfg.Environments) != 2 {
		t.Fatalf("Environments len = %d, want 2", len(cfg.Environments))
	}
	dev := cfg.Environments["dev"]
	if dev.Branch != "develop" {
		t.Errorf("dev.Branch = %q, want %q", dev.Branch, "develop")
	}
	if dev.Deployment != "my-app" {
		t.Errorf("dev.Deployment = %q, want %q", dev.Deployment, "my-app")
	}
	if dev.KubeContext != "dev-aks" {
		t.Errorf("dev.KubeContext = %q, want %q", dev.KubeContext, "dev-aks")
	}
	prd := cfg.Environments["prd"]
	if prd.Deployment != "" {
		t.Errorf("prd.Deployment = %q, want empty", prd.Deployment)
	}
}

func TestLoadMissing(t *testing.T) {
	_, err := Load(t.TempDir())
	if err == nil {
		t.Fatal("expected error for missing .ws.yaml")
	}
}

func TestLoadInvalidYAML(t *testing.T) {
	dir := t.TempDir()
	os.WriteFile(filepath.Join(dir, ".ws.yaml"), []byte(":::invalid"), 0644)

	_, err := Load(dir)
	if err == nil {
		t.Fatal("expected error for invalid YAML")
	}
}

func TestLoadDuplicateBranch(t *testing.T) {
	dir := t.TempDir()
	os.WriteFile(filepath.Join(dir, ".ws.yaml"), []byte(`environments:
  dev:
    branch: develop
  staging:
    branch: develop
`), 0644)

	_, err := Load(dir)
	if err == nil {
		t.Fatal("expected error for duplicate branch")
	}
}

func TestLoadGlobalFrom_Valid(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "config.yaml")
	os.WriteFile(path, []byte("scan_dirs:\n  - ~/Code\n  - /absolute/path\n"), 0644)

	cfg, err := loadGlobalFrom(path, "/home/test")
	if err != nil {
		t.Fatal(err)
	}
	if len(cfg.ScanDirs) != 2 {
		t.Fatalf("ScanDirs len = %d, want 2", len(cfg.ScanDirs))
	}
	if cfg.ScanDirs[0] != "/home/test/Code" {
		t.Errorf("ScanDirs[0] = %q, want %q", cfg.ScanDirs[0], "/home/test/Code")
	}
	if cfg.ScanDirs[1] != "/absolute/path" {
		t.Errorf("ScanDirs[1] = %q, want %q", cfg.ScanDirs[1], "/absolute/path")
	}
}

func TestLoadGlobalFrom_Missing(t *testing.T) {
	cfg, err := loadGlobalFrom("/nonexistent/config.yaml", "/home/test")
	if err != nil {
		t.Fatalf("missing file should return defaults, got error: %v", err)
	}
	if len(cfg.ScanDirs) != 2 {
		t.Fatalf("expected 2 default scan dirs, got %d", len(cfg.ScanDirs))
	}
}

func TestLoadGlobalFrom_BrokenYAML(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "config.yaml")
	os.WriteFile(path, []byte(":::broken"), 0644)

	_, err := loadGlobalFrom(path, dir)
	if err == nil {
		t.Fatal("expected error for broken YAML")
	}
}

func TestLoadGlobalFrom_TildeExpansion(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "config.yaml")
	os.WriteFile(path, []byte("scan_dirs:\n  - ~/projects\n  - ~/work\n"), 0644)

	cfg, err := loadGlobalFrom(path, "/Users/jozef")
	if err != nil {
		t.Fatal(err)
	}
	if cfg.ScanDirs[0] != "/Users/jozef/projects" {
		t.Errorf("ScanDirs[0] = %q, want %q", cfg.ScanDirs[0], "/Users/jozef/projects")
	}
}
