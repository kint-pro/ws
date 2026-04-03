# ws — Workspace Manager

Ein CLI-Tool das isolierte Entwicklungsumgebungen pro Branch/Environment verwaltet. Kombiniert git worktree, kint-vault, kubectl und tmux zu einem einzigen Command.

## Problem

Beim Wechsel zwischen Umgebungen (dev, prd, feature-branches) muss man Code stashen, Secrets neu laden, Cluster-Kontext wechseln und Terminal-Sessions manuell aufsetzen. Jeder Wechsel kostet Kontextverlust.

## Lösung

`ws` erstellt pro Umgebung einen vollständig isolierten Workspace: eigener Code-Stand, eigene Secrets, eigener Cluster-Kontext, eigene tmux-Session.

## Commands

```
ws open <projekt> [env]     Workspace erstellen oder attachen
ws close <projekt> [env]    tmux Session beenden + optional Worktree entfernen
ws list                     Alle offenen Workspaces (gefiltert)
ws logs <projekt> [env]     kubectl logs aus dem zugehörigen Cluster
ws status <projekt> [env]   Pod-Status, Deployments, Health
ws shell <projekt> [env]    kubectl exec in einen Pod
```

`[env]` ist optional. Ohne env wird `default_env` aus `.ws.yaml` verwendet.

## Globale Konfiguration: `~/.config/ws/config.yaml`

```yaml
scan_dirs:
  - ~/Code
  - ~/kint
  - ~/projects
```

Definiert wo `ws` nach Projekten sucht. Ohne Config-File: Default `~/Code` und `~/kint`.

## Flow: `ws open kint-app dev`

### 1. Projekt-Discovery

ws scannt die Verzeichnisse aus `~/.config/ws/config.yaml` nach Projekten mit `.ws.yaml`.

Bei Namenskollision: interaktive Auswahl, sortiert nach letzter Änderung.

```
$ ws open kint-app dev
Found 2 matches:
  1) ~/kint/kint-app    (modified 2h ago)
  2) ~/Code/kint-app    (modified 3d ago)
Which one? 1
```

Kein Caching — jedes Mal bewusste Entscheidung.

### 2. Workspace existiert nicht → erstellen

```
1. git worktree add ~/kint/kint-app--dev develop
2. cd ~/kint/kint-app--dev
3. Secrets laden (siehe Secrets-Strategie)
4. tmux new-session -s ws/kint-app/dev -c ~/kint/kint-app--dev
```

### 3. Workspace existiert bereits → attachen

```
1. kint-vault pull --env dev --force (nur wenn .kint-vault.yaml vorhanden)
2. tmux attach -t ws/kint-app/dev (oder switch-client wenn bereits in tmux)
```

Kein auto-pull, kein auto-merge. `git pull` ist Sache des Entwicklers.

### 4. Bereits in tmux

Wenn ws innerhalb einer tmux-Session aufgerufen wird: `tmux switch-client` statt `tmux new-session`. Kein Nesting.

## Secrets-Strategie

```
.kint-vault.yaml vorhanden?
  JA  → kint-vault pull --env <vault_env> --force
  NEIN → Worktree?
    JA  → kein Secrets-Schritt (Worktree erbt .kint-vault.yaml über git)
    NEIN → .env vorhanden?
      JA  → kint-vault init + kint-vault push --env <vault_env>
      NEIN → kein Secrets-Schritt
```

Auto-init nur im Hauptverzeichnis, nie in Worktrees. Worktrees erben `.kint-vault.yaml` über git — dort wird nur gepullt.

## Konfiguration: `.ws.yaml` im Projekt-Root (gitignored)

```yaml
default_env: dev

environments:
  dev:
    branch: develop
    vault_env: dev
    kube_context: kint-dev-aks
    namespace: kint-dev
    deployment: kint-app
  staging:
    branch: staging
    vault_env: staging
    kube_context: kint-staging-aks
    namespace: kint-staging
    deployment: kint-app
  prd:
    branch: main
    vault_env: prd
    kube_context: kint-prd-aks
    namespace: kint-prd
    deployment: kint-app
```

`.ws.yaml` gehört in die `.gitignore` des Projekts — es ist lokales Dev-Tooling, nicht Teil des Projekts.

- `default_env` — wird verwendet wenn `ws open kint-app` ohne env aufgerufen wird
- `deployment` — Deployment-Name für kubectl. Ohne Angabe: Projektname als Fallback
- Jedes Environment MUSS einen eigenen Branch haben. Git worktree erlaubt nicht zwei Worktrees auf demselben Branch.

## Worktree-Konvention

Worktrees werden mit `--` Suffix **neben dem Projekt-Verzeichnis** erstellt, egal wo das Projekt liegt:

```
Projekt in ~/kint/kint-app/:
  ~/kint/kint-app/          main (prd)
  ~/kint/kint-app--dev/     worktree für develop
  ~/kint/kint-app--staging/ worktree für staging

Projekt in ~/Code/kint-app/:
  ~/Code/kint-app/          main (prd)
  ~/Code/kint-app--dev/     worktree für develop
```

Das Original-Verzeichnis bleibt unberührt. Wenn das Original bereits auf dem Ziel-Branch steht (z.B. main für prd), wird kein Worktree erstellt.

## tmux Session-Naming

Sessions tragen das Prefix `ws/` zur Unterscheidung von manuellen tmux-Sessions:

```
ws/kint-app/dev
ws/kint-app/staging
ws/kint-app/prd
```

`ws list` filtert auf dieses Prefix. Eigene tmux-Sessions bleiben unsichtbar.

## State-Management

tmux Sessions SIND der Workspace-State. Kein eigenes State-File.

- `ws list` = `tmux ls` (gefiltert auf `ws/` Prefix)
- `ws close` = `tmux kill-session` + optional `git worktree remove`
- Terminal zu, später `ws open kint-app dev` = `tmux attach`

## kubectl Integration

Jeder kubectl-Aufruf nutzt explizit `--context` und `-n`. Der globale kubeconfig wird nie verändert.

```
ws logs   → kubectl logs -f deployment/<deployment> -n <namespace> --context <context>
ws status → kubectl get pods -n <namespace> --context <context>
ws shell  → kubectl exec -it deployment/<deployment> -n <namespace> --context <context> -- sh
```

`<deployment>` kommt aus dem `deployment` Feld in `.ws.yaml`. Fallback: Projektname.

## ws close

```
$ ws close kint-app dev
# 1. tmux kill-session -t ws/kint-app/dev
# 2. git worktree remove ~/kint/kint-app--dev
#    → Uncommitted changes: Warnung, kein force-delete
#    → Verzeichnis noch in Benutzung (anderes Terminal): Warnung, Worktree bleibt
```

Worktree-Removal ist best-effort. Schlägt es fehl (uncommitted changes, Verzeichnis in Benutzung), wird gewarnt aber nicht abgebrochen.

## Tech Stack

- Go (gleicher Stack wie kint-vault-cli und hq-board)
- Single binary, zero dependencies

## Abgrenzung

- Kein Kubernetes-Management-Tool (kein Lens/k9s Ersatz)
- Kein CI/CD-Tool
- Kein Editor-Launcher — was du im Workspace öffnest (Zed, Neovim, nichts) ist deine Sache
- Orchestriert nur existierende Tools zu einem einheitlichen Workspace-Konzept
