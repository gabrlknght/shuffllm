#!/usr/bin/env bash
# Is the Go toolchain the app is built with still safe and current?
#
#   scripts/check-go-upstream.sh        (from the repository root)
#
# Checks the toolchain pinned in go.mod, the one releases are built with:
#   - govulncheck: known vulnerabilities the app's code reaches, in the
#     standard library or in a dependency (the release build stops on these)
#   - go.dev: a newer patch release of the same Go version (they usually
#     carry security fixes before govulncheck lists them)
# Prints a report. Exit 0: nothing to do. Exit 1: something to fix.
# Exit 2: the check itself couldn't run.
set -uo pipefail

pinned=$(sed -nE 's/^toolchain go([0-9.]+)$/\1/p' go.mod)
[ -n "$pinned" ] || pinned=$(sed -nE 's/^go ([0-9.]+)$/\1/p' go.mod)
[ -n "$pinned" ] || { echo "no go or toolchain line in go.mod"; exit 2; }
minor=$(echo "$pinned" | cut -d. -f1,2)
todo=0

echo "Pinned toolchain: go$pinned (go.mod)"
echo

latest=$(curl -fsS --max-time 20 'https://go.dev/dl/?mode=json' |
  python3 -c 'import json, sys
m = sys.argv[1]
vs = [r["version"][2:] for r in json.load(sys.stdin) if r["stable"] and r["version"][2:].rsplit(".", 1)[0] == m]
print(max(vs, key=lambda v: [int(x) for x in v.split(".")]) if vs else "")' "$minor")
if [ -z "$latest" ]; then
  echo "Go releases: couldn't read go.dev/dl, or no stable go$minor.x listed (the series may be out of support: move to the current one)"
  todo=1
elif [ "$latest" != "$pinned" ]; then
  echo "Go releases: go$latest is out. Set it in go.mod with:  go mod edit -toolchain=go$latest"
  todo=1
else
  echo "Go releases: go$pinned is the newest go$minor.x"
fi
echo

# GOTOOLCHAIN makes the scan use the pinned version even where a newer Go is installed.
GOTOOLCHAIN="go$pinned" go run golang.org/x/vuln/cmd/govulncheck@v1.10.0 ./... > vuln.txt 2>&1
st=$? # go run reports govulncheck's "found some" (3) as 1: read its summary instead
if [ $st = 0 ]; then
  echo "govulncheck: no vulnerabilities reached by the app's code"
elif grep -q '^Your code is affected by' vuln.txt; then
  echo "govulncheck: the app's code reaches known vulnerabilities (a release build would stop here):"
  # Each one: its ID, its title (the next line) and where it's fixed
  awk '/^Vulnerability #/ {id=$3; getline; t=$0; sub(/^ +/, "", t); print "  - " id ": " t} /Fixed in:/ {sub(/^ +/, ""); print "    " $0}' vuln.txt
  grep '^Your code is affected by' vuln.txt | sed 's/^/  /'
  todo=1
else
  echo "govulncheck didn't run (exit $st):"; tail -20 vuln.txt; rm -f vuln.txt; exit 2
fi
rm -f vuln.txt
exit $todo
