package commands

import (
	"fmt"
	"strings"

	"github.com/kint-pro/ws/internal/output"
)

func CmdList() {
	out, err := run("tmux", "ls")
	if err != nil {
		output.Info("no open workspaces")
		return
	}
	for _, line := range strings.Split(out, "\n") {
		if strings.HasPrefix(line, sessionPrefix) {
			fmt.Println(line)
		}
	}
}
