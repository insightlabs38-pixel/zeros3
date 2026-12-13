#!/bin/bash
set -euo pipefail
here="$(cd "$(dirname "$0")" && pwd)"
src="$1";shift
test "$(git hash-object "$src")" = fdb3c553890488ad1c9da2f38c94a96513e60944
work="$(mktemp -d)"
trap 'rm -rf -- "$work"' EXIT
python3 "$here/extract.py" "$src" "$work/page.go"
cp "$here/main.go" "$work/main.go"
TMPDIR="$work" GOTOOLCHAIN=local go run "$work/page.go" "$work/main.go" "$@"
