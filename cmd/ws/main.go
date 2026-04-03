package main

import (
	"fmt"
	"os"

	"github.com/kint-pro/ws/internal/commands"
)

var version = "dev"

func usage() {
	fmt.Fprintf(os.Stderr, `ws — Workspace manager

Usage:
  ws <command> [args]

Commands:
  init                      Initialize .ws.yaml in current directory
  open   <project> [env]    Create or attach workspace
  close  <project> [env]    Kill session + remove worktree
  list                      List open workspaces
  logs   <project> [env]    Stream pod logs
  status <project> [env]    Show pod status
  shell  <project> [env]    Exec into pod

Flags:
  --version    Show version
  --help       Show this help

`)
}

func main() {
	if len(os.Args) < 2 {
		usage()
		os.Exit(1)
	}

	if os.Args[1] == "--version" || os.Args[1] == "-v" {
		fmt.Printf("ws %s\n", version)
		return
	}
	if os.Args[1] == "--help" || os.Args[1] == "-h" {
		usage()
		return
	}

	cmd := os.Args[1]
	args := os.Args[2:]

	switch cmd {
	case "init":
		commands.CmdInit()

	case "open":
		requireArgs(args, 1, "ws open <project> [env]")
		commands.CmdOpen(args[0], optionalArg(args, 1))

	case "close":
		requireArgs(args, 1, "ws close <project> [env]")
		commands.CmdClose(args[0], optionalArg(args, 1))

	case "list":
		commands.CmdList()

	case "logs":
		requireArgs(args, 1, "ws logs <project> [env]")
		commands.CmdLogs(args[0], optionalArg(args, 1))

	case "status":
		requireArgs(args, 1, "ws status <project> [env]")
		commands.CmdStatus(args[0], optionalArg(args, 1))

	case "shell":
		requireArgs(args, 1, "ws shell <project> [env]")
		commands.CmdShell(args[0], optionalArg(args, 1))

	default:
		fmt.Fprintf(os.Stderr, "Unknown command: %s\n\n", cmd)
		usage()
		os.Exit(1)
	}
}

func requireArgs(args []string, n int, usage string) {
	if len(args) < n {
		fmt.Fprintf(os.Stderr, "Usage: %s\n", usage)
		os.Exit(1)
	}
}

func optionalArg(args []string, i int) string {
	if i < len(args) {
		return args[i]
	}
	return ""
}
