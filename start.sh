#!/usr/bin/env bash
# Starts track-my-builds. Installs and rebuilds the screens only when needed.
# Options are passed on, for example: ./start.sh -open=false
set -euo pipefail
cd "$(dirname "${BASH_SOURCE[0]}")"

if grep -qi microsoft /proc/version 2>/dev/null; then
  echo "This is WSL (Linux). Run the script from Git Bash instead." >&2
  exit 1
fi

# Terminals opened before Go was installed don't know where it is.
command -v go >/dev/null || PATH="$PATH:/c/Program Files/Go/bin"

for tool in go npm; do
  command -v "$tool" >/dev/null || { echo "$tool is not installed. See README.md." >&2; exit 1; }
done

if [[ ! -f web/node_modules/.package-lock.json || web/package-lock.json -nt web/node_modules/.package-lock.json ]]; then
  echo "Installing the screen packages..."
  npm --prefix web install --no-fund --no-audit
  touch web/node_modules/.package-lock.json
fi

built=web/dist/index.html
if [[ ! -f $built ]] || [[ -n $(find web -path web/node_modules -prune -o -path web/dist -prune -o -type f -newer "$built" -print) ]]; then
  echo "Building the screens..."
  npm --prefix web run build
fi

echo "Starting track-my-builds. The first start can take a minute or two..."
# Not "go run": that starts a second process, which can keep running after this one stops.
# The tag packs the screens into it, so bin/tmb.exe also runs on its own.
go build -tags screens -o bin/tmb.exe .
exec bin/tmb.exe "$@"
