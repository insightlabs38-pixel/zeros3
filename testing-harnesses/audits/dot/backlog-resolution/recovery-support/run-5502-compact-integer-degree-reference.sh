#!/usr/bin/env bash
set -euo pipefail
r=$(realpath "$(dirname "$0")/..");cd "$r";out="$r/studies/5502/out"
mkdir -p "$out";exec 9>/tmp/native-stage-0329.lock;flock 9
test ! -f "$out/native-reference.exit" || exit "$(cat "$out/native-reference.exit")"
export PATH=/tmp/zs-go1275/go/bin:$PATH GOCACHE=/tmp/zs-dec31-gocache GOTOOLCHAIN=local GOPROXY=off GOMAXPROCS=2 GOGC=90 ZS_PYPI5500="$r/fixtures/pypi4979/events.jsonl.gz"
test "$(go version)" = "go version go1.27.5 linux/amd64"
sha256sum -c "$out/inputs-preflight.sha256";sha256sum -c "$out/fixture.sha256"
set +e;go test -v -run '^TestExactDegreeTable5502$' -timeout=10m studies/5502/reference_test.go >"$out/reference.txt" 2>&1
rc=$?;set -e;echo "$rc" >"$out/native-reference.exit";exit "$rc"
