# E2E Test

Automatisierter Test — einmal `./test_e2e.sh` ausführen, Ergebnis am Ende.

## Ausführen

```bash
make build
./test_e2e.sh
```

## Szenarien

```
Setup
  ├── Temp-Repos in /tmp/ws-e2e/ erstellen
  ├── Globale Config auf Temp-Dirs setzen
  └── tmux Server starten
Tests
  ├── CLI Basics
  │   ├── 1  --help zeigt Usage
  │   ├── 2  --version zeigt Version
  │   ├── 3  ohne Args → exit 1
  │   └── 4  unbekannter Command → exit 1
  ├── ws init
  │   ├── 5  erstellt .ws.yaml + .gitignore
  │   ├── 6  idempotent (kein Fehler bei zweitem Aufruf)
  │   └── 7  scheitert ausserhalb Git-Repo
  ├── ws open
  │   ├── 8  neuer Workspace → Worktree + tmux Session
  │   ├── 9  re-attach → kein neuer Worktree
  │   ├── 10 default_env wenn kein env angegeben
  │   ├── 11 prd → nutzt Original-Dir, kein Worktree
  │   ├── 12 staging → separater Worktree
  │   └── 13 Worktree neben Projekt (nicht hardcoded ~/Code/)
  ├── ws list
  │   └── 14 filtert auf ws/ Prefix
  ├── ws close
  │   ├── 15 Session + Worktree entfernt
  │   ├── 16 uncommitted changes → Warnung, Worktree bleibt
  │   ├── 17 prd → kein Worktree zu entfernen
  │   └── 18 default_env wenn kein env angegeben
  ├── Validierung
  │   ├── 19 Branch-Duplikat → Fehler
  │   └── 20 kaputte globale Config → fail-fast
  ├── Discovery
  │   ├── 21 Substring-Match
  │   ├── 22 Fuzzy-Match
  │   └── 23 kein Match → Fehler
  ├── Auto-Init
  │   └── 24 Repo ohne .ws.yaml → fragt, erstellt, macht weiter
  └── Fehlerfälle
      ├── 25 unbekanntes Projekt → Fehler
      ├── 26 unbekanntes Environment → Fehler
      └── 27 close nonexistent → graceful
Cleanup
  ├── tmux kill-server
  ├── Temp-Dirs löschen
  └── Globale Config entfernen
```
