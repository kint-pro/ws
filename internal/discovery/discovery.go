package discovery

import (
	"bufio"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"time"
)

type match struct {
	Dir     string
	ModTime int64
}

func Find(name string, scanDirs []string) (string, error) {
	exact, partial := scanProjects(name, scanDirs, true)

	matches := exact
	if len(matches) == 0 {
		matches = partial
	}
	if len(matches) == 0 {
		return offerInit(name, scanDirs)
	}
	if len(matches) == 1 {
		return matches[0].Dir, nil
	}

	sort.Slice(matches, func(i, j int) bool {
		return matches[i].ModTime > matches[j].ModTime
	})

	return selectInteractive(matches)
}

func scanProjects(name string, scanDirs []string, needsConfig bool) (exact []match, partial []match) {
	for _, base := range scanDirs {
		entries, err := os.ReadDir(base)
		if err != nil {
			continue
		}
		for _, e := range entries {
			if !e.IsDir() {
				continue
			}
			dir := filepath.Join(base, e.Name())
			if !isGitRoot(dir) {
				continue
			}
			if needsConfig && !hasWSConfig(dir) {
				continue
			}
			info, err := e.Info()
			if err != nil {
				continue
			}
			m := match{Dir: dir, ModTime: info.ModTime().Unix()}
			switch {
			case e.Name() == name:
				exact = append(exact, m)
			case strings.Contains(e.Name(), name) || fuzzyMatch(e.Name(), name):
				partial = append(partial, m)
			}
		}
	}
	return
}

func fuzzyMatch(name, pattern string) bool {
	j := 0
	for i := 0; i < len(name) && j < len(pattern); i++ {
		if name[i] == pattern[j] {
			j++
		}
	}
	return j == len(pattern)
}

func hasWSConfig(dir string) bool {
	_, err := os.Stat(filepath.Join(dir, ".ws.yaml"))
	return err == nil
}

func isGitRoot(dir string) bool {
	_, err := os.Stat(filepath.Join(dir, ".git"))
	return err == nil
}

func timeAgo(unix int64) string {
	d := time.Since(time.Unix(unix, 0))
	switch {
	case d < time.Minute:
		return "just now"
	case d < time.Hour:
		return fmt.Sprintf("%dm ago", int(d.Minutes()))
	case d < 24*time.Hour:
		return fmt.Sprintf("%dh ago", int(d.Hours()))
	default:
		return fmt.Sprintf("%dd ago", int(d.Hours()/24))
	}
}

func offerInit(name string, scanDirs []string) (string, error) {
	exact, partial := scanProjects(name, scanDirs, false)
	repos := exact
	if len(repos) == 0 {
		repos = partial
	}
	var candidates []string
	for _, r := range repos {
		candidates = append(candidates, r.Dir)
	}
	if len(candidates) == 0 {
		return "", fmt.Errorf("project %q not found in scan dirs", name)
	}

	dir := candidates[0]
	if len(candidates) > 1 {
		fmt.Fprintf(os.Stderr, "Found %d git repos without .ws.yaml:\n", len(candidates))
		for i, c := range candidates {
			fmt.Fprintf(os.Stderr, "  %d) %s\n", i+1, c)
		}
		fmt.Fprint(os.Stderr, "Initialize which? ")
		scanner := bufio.NewScanner(os.Stdin)
		if !scanner.Scan() {
			return "", fmt.Errorf("no selection")
		}
		choice, err := strconv.Atoi(strings.TrimSpace(scanner.Text()))
		if err != nil || choice < 1 || choice > len(candidates) {
			return "", fmt.Errorf("invalid selection")
		}
		dir = candidates[choice-1]
	} else {
		fmt.Fprintf(os.Stderr, "No .ws.yaml in %s. Initialize? [Y/n] ", dir)
		scanner := bufio.NewScanner(os.Stdin)
		if !scanner.Scan() {
			return "", fmt.Errorf("aborted")
		}
		answer := strings.TrimSpace(strings.ToLower(scanner.Text()))
		if answer != "" && answer != "y" && answer != "yes" {
			return "", fmt.Errorf("aborted")
		}
	}

	if err := initWSConfig(dir); err != nil {
		return "", err
	}
	return dir, nil
}

func initWSConfig(dir string) error {
	wsPath := filepath.Join(dir, ".ws.yaml")
	template := []byte("default_env: dev\n\nenvironments:\n  dev:\n    branch: develop\n  prd:\n    branch: main\n")
	if err := os.WriteFile(wsPath, template, 0644); err != nil {
		return fmt.Errorf("write .ws.yaml: %v", err)
	}
	fmt.Fprintf(os.Stderr, "\033[32m\u2713\033[0m created %s\n", wsPath)

	ignorePath := filepath.Join(dir, ".gitignore")
	data, _ := os.ReadFile(ignorePath)
	content := string(data)
	for _, line := range strings.Split(content, "\n") {
		if line == ".ws.yaml" {
			return nil
		}
	}
	f, err := os.OpenFile(ignorePath, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
	if err != nil {
		return nil
	}
	defer f.Close()
	prefix := ""
	if len(content) > 0 && content[len(content)-1] != '\n' {
		prefix = "\n"
	}
	f.WriteString(prefix + ".ws.yaml\n")
	fmt.Fprintf(os.Stderr, "\033[32m\u2713\033[0m added .ws.yaml to .gitignore\n")
	return nil
}

func selectInteractive(matches []match) (string, error) {
	fmt.Fprintf(os.Stderr, "Found %d matches:\n", len(matches))
	for i, m := range matches {
		fmt.Fprintf(os.Stderr, "  %d) %s    (modified %s)\n", i+1, m.Dir, timeAgo(m.ModTime))
	}
	fmt.Fprint(os.Stderr, "Which one? ")

	scanner := bufio.NewScanner(os.Stdin)
	if !scanner.Scan() {
		return "", fmt.Errorf("no selection")
	}
	choice, err := strconv.Atoi(strings.TrimSpace(scanner.Text()))
	if err != nil || choice < 1 || choice > len(matches) {
		return "", fmt.Errorf("invalid selection: %s", scanner.Text())
	}
	return matches[choice-1].Dir, nil
}
