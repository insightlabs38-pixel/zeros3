#!/usr/bin/env bash
set -euo pipefail
d=$(realpath "$1");old=$(realpath "$2");oldsha=$3;new=$(realpath "$4");newsha=$5
[[ "$(git hash-object "$old")" == "$oldsha" && "$(git hash-object "$new")" == "$newsha" ]]
tmp=$(mktemp -d "${TMPDIR:-/tmp}/zs-lance-compat-1987.XXXXXX");trap 'rm -rf "$tmp"' EXIT
mkdir -p "$tmp/src" "$d/out";export GOTOOLCHAIN=local GOPROXY=off GOMAXPROCS=2 GOGC=35 GOTMPDIR="$tmp"
cp "$d/regression_test.go" "$tmp/src/";cp /tmp/zs-resume/owner_helpers1467_test.go "$tmp/src/owner_helpers_test.go"
for arm in new old;do
 src=$old;[[ "$arm" == new ]] && src=$new
 cp "$src" "$tmp/src/zeros3.go";(cd "$tmp/src";go test -c -o "$tmp/$arm" *.go) >"$d/out/build-$arm.txt" 2>&1
 git hash-object "$src" >"$d/out/engine-$arm.txt";sha256sum "$tmp/$arm" >>"$d/out/binary.sha256"
 env GOGC=90 ZS_DOT_LANCE_COMPAT_STORE="$tmp/compat" ZS_DOT_LANCE_COMPAT_MODE="$arm" "$tmp/$arm" -test.run '^TestLanceConcatCompatibility1987$|^TestLanceBest1987$' -test.v -test.timeout=10m >"$d/out/$arm.txt" 2>&1
done
echo 0 > "$d/out/qualification.exit"
