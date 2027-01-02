#!/usr/bin/env bash
set -euo pipefail
r=$(realpath "$(dirname "$0")/..");cd "$r";out=studies/5650/out
test ! -f "$out/external-reference.exit" || exit "$(cat "$out/external-reference.exit")"
export PATH=/tmp/zs-go1275/go/bin:$PATH GOCACHE=/tmp/zs-alt5538cache GOMAXPROCS=1 GOTOOLCHAIN=local GOPROXY=off
test "$(go version)" = "go version go1.27.5 linux/amd64"
sha256sum -c "$out/inputs-preflight.sha256"
if ! sha256sum -c "$out/fixture.sha256";then mkdir -p /tmp/zs-flight5564;curl -fLsS --retry 2 --max-time 90 https://raw.githubusercontent.com/jpatokal/openflights/e119ba4745095a28765224aeead6c350f6d5f126/data/routes.dat -o /tmp/zs-flight5564/routes.dat;fi
sha256sum -c "$out/fixture.sha256"
set +e
nice -n 10 go run studies/5650/reference.go /tmp/zs-flight5564/routes.dat > "$out/external-reference.txt" 2>&1
rc=$?;set -e;echo "$rc" > "$out/external-reference.exit";exit "$rc"
