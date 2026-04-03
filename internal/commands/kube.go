package commands

import "fmt"

func CmdLogs(project, env string) {
	_, envCfg, _ := resolveProjectEnv(project, env)
	dep := deploymentName(envCfg, project)
	runInteractive("kubectl", "logs", "-f",
		fmt.Sprintf("deployment/%s", dep),
		"-n", envCfg.Namespace,
		"--context", envCfg.KubeContext,
	)
}

func CmdStatus(project, env string) {
	_, envCfg, _ := resolveProjectEnv(project, env)
	runInteractive("kubectl", "get", "pods",
		"-n", envCfg.Namespace,
		"--context", envCfg.KubeContext,
	)
}

func CmdShell(project, env string) {
	_, envCfg, _ := resolveProjectEnv(project, env)
	dep := deploymentName(envCfg, project)
	runInteractive("kubectl", "exec", "-it",
		fmt.Sprintf("deployment/%s", dep),
		"-n", envCfg.Namespace,
		"--context", envCfg.KubeContext,
		"--", "sh",
	)
}
