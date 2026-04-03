package commands

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/kint-pro/ws/internal/output"
)

const wsTemplate = `default_env: dev

environments:
  dev:
    branch: develop
  prd:
    branch: main
`

func CmdInit() {
	dir, err := os.Getwd()
	if err != nil {
		fatal(err.Error())
	}

	wsPath := filepath.Join(dir, ".ws.yaml")
	if _, err := os.Stat(wsPath); err == nil {
		output.Ok(".ws.yaml already exists")
		return
	}

	gitPath := filepath.Join(dir, ".git")
	if _, err := os.Stat(gitPath); err != nil {
		fatal("not a git repository")
	}

	if err := os.WriteFile(wsPath, []byte(wsTemplate), 0644); err != nil {
		fatal(fmt.Sprintf("write .ws.yaml: %v", err))
	}
	output.Ok(fmt.Sprintf("created %s", wsPath))

	addToGitignore(dir)
}

func addToGitignore(dir string) {
	path := filepath.Join(dir, ".gitignore")
	data, _ := os.ReadFile(path)
	content := string(data)

	for _, line := range splitLines(content) {
		if line == ".ws.yaml" {
			return
		}
	}

	f, err := os.OpenFile(path, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
	if err != nil {
		output.Warn(fmt.Sprintf("could not update .gitignore: %v", err))
		return
	}
	defer f.Close()

	prefix := ""
	if len(content) > 0 && content[len(content)-1] != '\n' {
		prefix = "\n"
	}
	f.WriteString(prefix + ".ws.yaml\n")
	output.Ok("added .ws.yaml to .gitignore")
}

func splitLines(s string) []string {
	var lines []string
	start := 0
	for i := 0; i < len(s); i++ {
		if s[i] == '\n' {
			lines = append(lines, s[start:i])
			start = i + 1
		}
	}
	if start < len(s) {
		lines = append(lines, s[start:])
	}
	return lines
}
