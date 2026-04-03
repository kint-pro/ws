#!/usr/bin/env bash
set -euo pipefail

WS="./ws"
E2E="/tmp/ws-e2e"
PASS=0
FAIL=0
REAL_TMUX=""

red()   { printf "\033[31m%s\033[0m" "$1"; }
green() { printf "\033[32m%s\033[0m" "$1"; }

assert() {
  local name="$1"
  shift
  if "$@" >/dev/null 2>&1; then
    PASS=$((PASS + 1))
    printf "  $(green "PASS")  %s\n" "$name"
  else
    FAIL=$((FAIL + 1))
    printf "  $(red "FAIL")  %s\n" "$name"
  fi
}

assert_fail() {
  local name="$1"
  shift
  if ! "$@" >/dev/null 2>&1; then
    PASS=$((PASS + 1))
    printf "  $(green "PASS")  %s\n" "$name"
  else
    FAIL=$((FAIL + 1))
    printf "  $(red "FAIL")  %s\n" "$name"
  fi
}

assert_output() {
  local name="$1"
  local pattern="$2"
  shift 2
  local out
  out=$("$@" 2>&1) || true
  if echo "$out" | grep -q "$pattern"; then
    PASS=$((PASS + 1))
    printf "  $(green "PASS")  %s\n" "$name"
  else
    FAIL=$((FAIL + 1))
    printf "  $(red "FAIL")  %s — expected '%s' in output\n" "$name" "$pattern"
    echo "         got: $out"
  fi
}

assert_exists()    { assert "$1" test -e "$2"; }
assert_not_exists() { assert "$1" test ! -e "$2"; }

ws_open() {
  TMUX="$REAL_TMUX" "$WS" open "$@" 2>&1
}

# ── Setup ──────────────────────────────────────────────────

printf "\n── Setup ──\n"

# Save existing config
cp ~/.config/ws/config.yaml ~/.config/ws/config.yaml.e2e-bak 2>/dev/null || true

# Clean slate
tmux kill-server 2>/dev/null || true
rm -rf "$E2E"
mkdir -p "$E2E/code" "$E2E/kint"

# Repo: my-app (main project)
(
  cd "$E2E/code" && mkdir my-app && cd my-app
  git init -b main -q
  echo "hello" > README.md && git add . && git commit -q -m "init"
  git branch develop && git branch staging
  cat > .ws.yaml << 'YAML'
default_env: dev

environments:
  dev:
    branch: develop
    vault_env: dev
    deployment: my-app-web
  staging:
    branch: staging
  prd:
    branch: main
YAML
  git add -f .ws.yaml && git commit -q -m "config"
)

# Repo: kint-dashboard (fuzzy match target)
(
  cd "$E2E/kint" && mkdir kint-dashboard && cd kint-dashboard
  git init -b main -q
  echo "dash" > README.md && git add . && git commit -q -m "init"
  git branch develop
  cat > .ws.yaml << 'YAML'
default_env: dev

environments:
  dev:
    branch: develop
  prd:
    branch: main
YAML
  git add -f .ws.yaml && git commit -q -m "config"
)

# Repo: kint-api (no .ws.yaml, for auto-init)
(
  cd "$E2E/kint" && mkdir kint-api && cd kint-api
  git init -b main -q
  echo "api" > README.md && git add . && git commit -q -m "init"
  git branch develop
)

# Repo: broken-app (duplicate branches)
(
  cd "$E2E/code" && mkdir broken-app && cd broken-app
  git init -b main -q
  echo "x" > f && git add . && git commit -q -m "init"
  cat > .ws.yaml << 'YAML'
environments:
  dev:
    branch: main
  staging:
    branch: main
YAML
  git add -f .ws.yaml && git commit -q -m "broken"
)

# Global config
mkdir -p ~/.config/ws
cat > ~/.config/ws/config.yaml << YAML
scan_dirs:
  - $E2E/code
  - $E2E/kint
YAML

# tmux server
tmux new-session -d -s _e2e_setup
REAL_TMUX=$(tmux display -p -t _e2e_setup '#{socket_path},#{pid},0')

printf "  repos:  my-app, kint-dashboard, kint-api, broken-app\n"
printf "  config: ~/.config/ws/config.yaml\n"
printf "  tmux:   server running\n"

# ── CLI Basics ─────────────────────────────────────────────

printf "\n── CLI Basics ──\n"

assert_output "1  --help zeigt Usage"         "Usage"            "$WS" --help
assert_output "2  --version zeigt Version"     "ws "              "$WS" --version
assert_fail   "3  ohne Args → exit 1"                            "$WS"
assert_fail   "4  unbekannter Command → exit 1"                  "$WS" nonsense

# ── ws init ────────────────────────────────────────────────

printf "\n── ws init ──\n"

(
  mkdir -p "$E2E/code/init-test" && cd "$E2E/code/init-test"
  git init -b main -q && echo x > f && git add . && git commit -q -m "init"
)

assert_output "5  erstellt .ws.yaml"           "created"          bash -c "cd $E2E/code/init-test && $PWD/$WS init"
assert_exists "   .ws.yaml angelegt"           "$E2E/code/init-test/.ws.yaml"
assert_exists "   .gitignore angelegt"         "$E2E/code/init-test/.gitignore"
assert_output "6  idempotent"                  "already exists"   bash -c "cd $E2E/code/init-test && $PWD/$WS init"
assert_output "7  scheitert ausserhalb Git"    "not a git"        bash -c "cd /tmp && $PWD/$WS init"

# ── ws open ────────────────────────────────────────────────

printf "\n── ws open ──\n"

ws_open my-app dev >/dev/null 2>&1
assert_exists     "8  Worktree erstellt"                "$E2E/code/my-app--dev"
assert_output     "   Branch ist develop"               "develop"  git -C "$E2E/code/my-app--dev" branch --show-current
assert            "   tmux Session existiert"           tmux has-session -t "ws/my-app/dev"

ws_open my-app dev >/dev/null 2>&1
assert_output     "9  re-attach (existing worktree)"    "existing worktree"  bash -c "TMUX='$REAL_TMUX' $PWD/$WS open my-app dev"

ws_open my-app >/dev/null 2>&1
assert_output     "10 default_env"                      "ws/my-app/dev"  bash -c "TMUX='$REAL_TMUX' $PWD/$WS open my-app"

ws_open my-app prd >/dev/null 2>&1
assert_output     "11 prd nutzt Original-Dir"           "already on main"  bash -c "TMUX='$REAL_TMUX' $PWD/$WS open my-app prd"
assert_not_exists "   kein prd Worktree"                "$E2E/code/my-app--prd"

ws_open my-app staging >/dev/null 2>&1
assert_exists     "12 staging Worktree"                 "$E2E/code/my-app--staging"

ws_open kint-dashboard dev >/dev/null 2>&1
assert_exists     "13 Worktree neben Projekt in /kint/" "$E2E/kint/kint-dashboard--dev"
assert_not_exists "   nicht in /code/"                  "$E2E/code/kint-dashboard--dev"

# ── ws list ────────────────────────────────────────────────

printf "\n── ws list ──\n"

tmux new-session -d -s private-session
LIST_OUT=$("$WS" list 2>&1)
echo "$LIST_OUT" | grep -q "ws/my-app/dev" && echo "$LIST_OUT" | grep -qv "private-session"
assert_output "14 filtert auf ws/ Prefix"    "ws/"  "$WS" list
tmux kill-session -t private-session

# ── ws close ───────────────────────────────────────────────

printf "\n── ws close ──\n"

"$WS" close my-app staging >/dev/null 2>&1
assert_not_exists "15 Worktree entfernt"                   "$E2E/code/my-app--staging"
assert_fail       "   Session weg"                         tmux has-session -t "ws/my-app/staging"

# Reopen staging for dirty test
ws_open my-app staging >/dev/null 2>&1
echo "dirty" > "$E2E/code/my-app--staging/dirty.txt"
CLOSE_OUT=$("$WS" close my-app staging 2>&1)
assert_exists     "16 uncommitted → Worktree bleibt"       "$E2E/code/my-app--staging"
assert_output     "   Warnung ausgegeben"                  "worktree not removed"  echo "$CLOSE_OUT"
# cleanup
rm "$E2E/code/my-app--staging/dirty.txt"
git -C "$E2E/code/my-app" worktree remove "$E2E/code/my-app--staging" 2>/dev/null || true

"$WS" close my-app prd >/dev/null 2>&1
assert_exists     "17 prd close → Original-Dir bleibt"     "$E2E/code/my-app"

ws_open my-app dev >/dev/null 2>&1
"$WS" close my-app >/dev/null 2>&1
assert_not_exists "18 close mit default_env"               "$E2E/code/my-app--dev"

# ── Validierung ────────────────────────────────────────────

printf "\n── Validierung ──\n"

assert_output "19 Branch-Duplikat"            "share branch"     "$WS" open broken-app dev
assert_fail   "   exit 1"                                        "$WS" open broken-app dev

cp ~/.config/ws/config.yaml ~/.config/ws/config.yaml.tmp
echo ":::broken" > ~/.config/ws/config.yaml
assert_output "20 kaputte Config → fail-fast"  "config.yaml"     "$WS" open my-app dev
assert_fail   "   exit 1"                                        "$WS" open my-app dev
cp ~/.config/ws/config.yaml.tmp ~/.config/ws/config.yaml
rm ~/.config/ws/config.yaml.tmp

# ── Discovery ─────────────────────────────────────────────

printf "\n── Discovery ──\n"

ws_open dashboard dev >/dev/null 2>&1
assert            "21 Substring-Match 'dashboard'"   tmux has-session -t "ws/dashboard/dev"
"$WS" close dashboard dev >/dev/null 2>&1
git -C "$E2E/kint/kint-dashboard" worktree remove "$E2E/kint/kint-dashboard--dev" 2>/dev/null || true

ws_open kdash dev >/dev/null 2>&1
assert            "22 Fuzzy-Match 'kdash'"           tmux has-session -t "ws/kdash/dev"
"$WS" close kdash dev >/dev/null 2>&1
git -C "$E2E/kint/kint-dashboard" worktree remove "$E2E/kint/kint-dashboard--dev" 2>/dev/null || true

assert_fail       "23 kein Match → Fehler"                       "$WS" open zzznope dev

# ── Auto-Init ─────────────────────────────────────────────

printf "\n── Auto-Init ──\n"

echo "y" | "$WS" open kint-api dev >/dev/null 2>&1
assert_exists     "24 .ws.yaml erstellt"               "$E2E/kint/kint-api/.ws.yaml"
assert_exists     "   .gitignore erstellt"             "$E2E/kint/kint-api/.gitignore"

# ── Fehlerfälle ────────────────────────────────────────────

printf "\n── Fehlerfälle ──\n"

assert_output "25 unbekanntes Projekt"         "not found"        "$WS" open xyznonexistent dev
assert_output "26 unbekanntes Environment"     "not found"        "$WS" open my-app fantasy
assert_output "27 close nonexistent → graceful" "no session"      "$WS" close nonexistent dev

# ── Cleanup ────────────────────────────────────────────────

printf "\n── Cleanup ──\n"

tmux kill-server 2>/dev/null || true
rm -rf "$E2E"
rm -f ~/.config/ws/config.yaml
if [ -f ~/.config/ws/config.yaml.e2e-bak ]; then
  mv ~/.config/ws/config.yaml.e2e-bak ~/.config/ws/config.yaml
  printf "  restored ~/.config/ws/config.yaml\n"
else
  rmdir ~/.config/ws 2>/dev/null || true
fi

# ── Result ─────────────────────────────────────────────────

printf "\n── Result ──\n"
TOTAL=$((PASS + FAIL))
if [ "$FAIL" -eq 0 ]; then
  printf "  $(green "$PASS/$TOTAL PASS")\n\n"
  exit 0
else
  printf "  $(green "$PASS passed"), $(red "$FAIL failed") of $TOTAL\n\n"
  exit 1
fi
