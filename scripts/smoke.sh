#!/usr/bin/env bash
# Smoke-test a release archive the way a user would run it.
#   scripts/smoke.sh dist/llm-deckbuilder-v1.0.0-linux-amd64.tar.gz [version] [runner]
# runner: optional command prefix, e.g. "qemu-aarch64-static" or "arch -x86_64".
set -euo pipefail

archive=${1:?usage: smoke.sh <archive> [expected-version] [runner]}
want=${2:-}
runner=${3:-}
port=${SMOKE_PORT:-19876}
work=$(mktemp -d)
pid=""
# Stop the server and wait for it to exit before deleting its files: Windows
# keeps them locked until the process is gone. Cleanup never fails the test.
cleanup() {
  if [ -n "$pid" ]; then kill "$pid" 2>/dev/null || true; wait "$pid" 2>/dev/null || true; fi
  for _ in 1 2 3 4 5; do rm -rf "$work" 2>/dev/null && return 0; sleep 1; done
  echo "  (note: couldn't delete $work)"; return 0
}
trap cleanup EXIT

step() { printf '  %-44s' "$1"; }
ok()   { echo "ok${1:+  ($1)}"; }
fail() { echo "FAILED: $*"; [ -f "$work/server.log" ] && sed 's/^/    | /' "$work/server.log"; exit 1; }

echo "Smoke test: $(basename "$archive")"
step "extract archive"
case "$archive" in
  *.tar.gz) tar -C "$work" -xzf "$archive" ;;
  *.zip)
    if command -v unzip >/dev/null 2>&1; then unzip -q "$archive" -d "$work"
    else # Windows runners: use PowerShell's built-in extractor
      powershell -NoProfile -Command "Expand-Archive -LiteralPath '$(cygpath -w "$archive")' -DestinationPath '$(cygpath -w "$work")'"
    fi ;;
  *) fail "unknown archive type" ;;
esac
# (on macOS the top-level llm-deckbuilder is a shortcut into the .app)
bin=$(find "$work" -maxdepth 2 \( -type f -o -type l \) \( -name llm-deckbuilder -o -name llm-deckbuilder.exe \) | head -1)
[ -n "$bin" ] || fail "binary not found in archive"
ok "$(basename "$(dirname "$bin")")"

step "README included"
[ -f "$(dirname "$bin")/README.md" ] && ok || fail "README.md missing"

if [ -L "$bin" ]; then
  step "macOS app bundle"
  app="$(dirname "$bin")/LLM Deckbuilder.app/Contents"
  [ -f "$app/Info.plist" ] && [ -f "$app/Resources/AppIcon.icns" ] && [ -x "$app/MacOS/llm-deckbuilder" ] \
    && ok "LLM Deckbuilder.app" || fail "incomplete .app"
fi

step "executable bit kept"
case "$bin" in *.exe) ok "n/a on Windows" ;; *) [ -x "$bin" ] && ok || fail "not executable" ;; esac

step "--version"
v=$($runner "$bin" --version)
[ -z "$want" ] || [[ "$v" == *"$want"* ]] || fail "got '$v', want '$want'"
ok "$v"

step "server starts"
DB_DIR="$work/db" PORT=$port NO_BROWSER=1 OLLAMA_URL=off LMSTUDIO_URL=off GGUF_SCAN=off SEED_INI="$work/none.ini" \
  $runner "$bin" >"$work/server.log" 2>&1 &
pid=$!
for _ in $(seq 60); do curl -fs "localhost:$port/api/version" >/dev/null 2>&1 && break; sleep 0.5; done
curl -fs "localhost:$port/api/version" >/dev/null || fail "no response on :$port"
ok "pid $pid"

base="http://localhost:$port"
step "page served"
page=$(curl -fs "$base/") || fail "page request failed"
[[ "$page" == *'<title>LLM Deckbuilder</title>'* ]] && ok || fail "page title missing"

step "assets served (fonts, translations)"
ja=$(curl -fs "$base/i18n/ja.json") || fail "translations missing"
curl -fs -o /dev/null "$base/fonts/inter-var.woff2" && [[ "$ja" == *'"act.import"'* ]] && ok || fail "asset missing"

step "security headers"
hdrs=$(curl -fsI "$base/") || fail "header request failed"
hdrs=$(printf '%s' "$hdrs" | tr '[:upper:]' '[:lower:]')
[[ "$hdrs" == *'content-security-policy'* ]] && ok || fail "CSP header missing"

step "keep-alive for app mode"
code=$(curl -s -o /dev/null -w '%{http_code}' "$base/api/alive")
[ "$code" = 204 ] && ok || fail "HTTP $code"

step "add a card (JSON API)"
code=$(curl -s -o /dev/null -w '%{http_code}' -X POST -H 'Content-Type: application/json' -d '{"name":"smoke-test","category":"coder"}' "$base/api/models")
[ "$code" = 201 ] && ok || fail "HTTP $code"

step "cross-site write refused"
code=$(curl -s -o /dev/null -w '%{http_code}' -X POST -H 'Origin: https://evil.example' -H 'Content-Type: application/json' -d '{"name":"x"}' "$base/api/models")
[ "$code" = 403 ] && ok || fail "HTTP $code (expected 403)"

step "import runs"
seed=$(curl -fs -X POST "$base/api/seed") || fail "import request failed"
[[ "$seed" == *'"sources"'* ]] && ok || fail "import failed"

step "card stored"
list=$(curl -fs "$base/api/models") || fail "list request failed"
[[ "$list" == *'"smoke-test"'* ]] && ok || fail "card not found"

echo "All checks passed."
