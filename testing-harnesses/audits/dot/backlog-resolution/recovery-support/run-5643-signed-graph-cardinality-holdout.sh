#!/usr/bin/env bash
set -euo pipefail
r=$(realpath "$(dirname "$0")/..");cd "$r";out=studies/5643/out
test ! -f "$out/external-reference.exit" || exit "$(cat "$out/external-reference.exit")"
export PATH=/tmp/zs-go1275/go/bin:$PATH GOCACHE=/tmp/zs-alt5538cache GOMAXPROCS=1 GOTOOLCHAIN=local GOPROXY=off
test "$(go version)" = "go version go1.27.5 linux/amd64"
sha256sum -c "$out/inputs-preflight.sha256"
if ! sha256sum -c "$out/fixture.sha256";then mkdir -p /tmp/zs-card5643;while read -r h p;do curl -fLsS --retry 2 --max-time 90 "https://snap.stanford.edu/data/$(basename "$p")" -o "$p";done < "$out/fixture.sha256";fi
sha256sum -c "$out/fixture.sha256"
set +e
nice -n 10 go run studies/5643/reference.go /tmp/zs-card5643/*.txt.gz > "$out/external-reference.txt" 2>&1
rc=$?;set -e;echo "$rc" > "$out/external-reference.exit";exit "$rc"
