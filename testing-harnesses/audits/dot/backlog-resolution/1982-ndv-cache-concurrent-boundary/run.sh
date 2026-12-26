#!/usr/bin/env bash
set -euo pipefail
d=$(realpath "$1");base=$(realpath "$2");sha=$3;[[ "$(git hash-object "$base")" == "$sha" ]]
mkdir -p "$d/out";tmp=$(mktemp -d "${TMPDIR:-/tmp}/zs-ndv-cache-1982.XXXXXX");trap 'rm -rf "$tmp"' EXIT
cp "$base" "$tmp/zeros3.go";cp "$d/regression_test.go" "$tmp/";cp /tmp/zs-resume/owner_helpers1467_test.go "$tmp/owner_helpers_test.go"
export GOTOOLCHAIN=local GOPROXY=off GOMAXPROCS=2 GOGC=35 GOTMPDIR="$tmp"
(cd "$tmp";go test -race -c -o "$tmp/test" *.go) >"$d/out/build.txt" 2>&1
env GOGC=90 "$tmp/test" -test.run '^TestBacklogNativeNDVCacheBoundary1982$' -test.v -test.timeout=8m >"$d/out/panel.txt" 2>&1
echo 0 >"$d/out/qualification.exit"
