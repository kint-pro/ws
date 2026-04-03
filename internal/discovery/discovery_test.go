package discovery

import (
	"os"
	"path/filepath"
	"testing"
)

func TestIsGitRoot_Directory(t *testing.T) {
	dir := t.TempDir()
	os.Mkdir(filepath.Join(dir, ".git"), 0755)
	if !isGitRoot(dir) {
		t.Error("expected true for .git directory")
	}
}

func TestIsGitRoot_File(t *testing.T) {
	dir := t.TempDir()
	os.WriteFile(filepath.Join(dir, ".git"), []byte("gitdir: ../main/.git/worktrees/dev"), 0644)
	if !isGitRoot(dir) {
		t.Error("expected true for .git file (worktree)")
	}
}

func TestIsGitRoot_Missing(t *testing.T) {
	if isGitRoot(t.TempDir()) {
		t.Error("expected false for missing .git")
	}
}

func TestHasWSConfig(t *testing.T) {
	dir := t.TempDir()
	if hasWSConfig(dir) {
		t.Error("expected false for missing .ws.yaml")
	}
	os.WriteFile(filepath.Join(dir, ".ws.yaml"), []byte("{}"), 0644)
	if !hasWSConfig(dir) {
		t.Error("expected true after creating .ws.yaml")
	}
}

func TestFind_SingleMatch(t *testing.T) {
	base := t.TempDir()
	project := filepath.Join(base, "my-project")
	os.Mkdir(project, 0755)
	os.Mkdir(filepath.Join(project, ".git"), 0755)
	os.WriteFile(filepath.Join(project, ".ws.yaml"), []byte("environments: {}"), 0644)

	dir, err := Find("my-project", []string{base})
	if err != nil {
		t.Fatal(err)
	}
	if dir != project {
		t.Errorf("got %q, want %q", dir, project)
	}
}

func TestFind_NoMatch(t *testing.T) {
	_, err := Find("nonexistent", []string{t.TempDir()})
	if err == nil {
		t.Fatal("expected error for no matches")
	}
}

func TestFind_SkipNonGit(t *testing.T) {
	base := t.TempDir()
	project := filepath.Join(base, "no-git")
	os.Mkdir(project, 0755)
	os.WriteFile(filepath.Join(project, ".ws.yaml"), []byte("{}"), 0644)

	_, err := Find("no-git", []string{base})
	if err == nil {
		t.Fatal("expected error: dir without .git should be skipped")
	}
}

func TestFind_SkipNoConfig(t *testing.T) {
	base := t.TempDir()
	project := filepath.Join(base, "no-config")
	os.Mkdir(project, 0755)
	os.Mkdir(filepath.Join(project, ".git"), 0755)

	_, err := Find("no-config", []string{base})
	if err == nil {
		t.Fatal("expected error: dir without .ws.yaml should be skipped")
	}
}

func TestFind_WorktreeGitFile(t *testing.T) {
	base := t.TempDir()
	project := filepath.Join(base, "worktree-project")
	os.Mkdir(project, 0755)
	os.WriteFile(filepath.Join(project, ".git"), []byte("gitdir: ../main/.git/worktrees/dev"), 0644)
	os.WriteFile(filepath.Join(project, ".ws.yaml"), []byte("environments: {}"), 0644)

	dir, err := Find("worktree-project", []string{base})
	if err != nil {
		t.Fatalf("worktree with .git file should be found: %v", err)
	}
	if dir != project {
		t.Errorf("got %q, want %q", dir, project)
	}
}

func TestFind_MultipleScanDirs(t *testing.T) {
	base1 := t.TempDir()
	base2 := t.TempDir()
	project := filepath.Join(base2, "my-app")
	os.Mkdir(project, 0755)
	os.Mkdir(filepath.Join(project, ".git"), 0755)
	os.WriteFile(filepath.Join(project, ".ws.yaml"), []byte("{}"), 0644)

	dir, err := Find("my-app", []string{base1, base2})
	if err != nil {
		t.Fatal(err)
	}
	if dir != project {
		t.Errorf("got %q, want %q", dir, project)
	}
}

func TestFind_SkipsMissingScanDir(t *testing.T) {
	base := t.TempDir()
	project := filepath.Join(base, "found")
	os.Mkdir(project, 0755)
	os.Mkdir(filepath.Join(project, ".git"), 0755)
	os.WriteFile(filepath.Join(project, ".ws.yaml"), []byte("{}"), 0644)

	dir, err := Find("found", []string{"/nonexistent/path", base})
	if err != nil {
		t.Fatal(err)
	}
	if dir != project {
		t.Errorf("got %q, want %q", dir, project)
	}
}
