#!/usr/bin/env bash
set -euo pipefail
r=$(realpath "$(dirname "$0")/..");cd "$r";out=studies/5190/out
mkdir -p "$out"
test "$(cat studies/5180/out/native-reference.exit)" = 0
export GOTOOLCHAIN=local GOPROXY=off GOCACHE=/tmp/zs-dec31-gocache GOMAXPROCS=2
export PATH=/tmp/zs-go1275/go/bin:$PATH
test "$(go version)" = 'go version go1.27.5 linux/amd64'
exec 9>/tmp/zs-lightweight-5190.lock;flock 9
work=$(mktemp -d /tmp/zs-5190.XXXXXX);trap 'rm -rf "$work"' EXIT
sha256sum -c "$out/inputs.sha256"
python studies/5190/generate.py "$work"
cp studies/5190/compare.go "$work/compare.go"
set +e
go run "$work"/*.go "$r/studies/5180/out" >"$out/reference.jsonl" 2>"$out/reference-error.txt";v=$?;set -e;echo "$v" >"$out/reference.exit";exit "$v"
