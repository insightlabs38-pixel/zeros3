#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";r="$PWD";d="$(dirname "$PWD")"
exec 9>native-stage-0329.lock;flock -w 7200 9
test ! -f lr865/run.exit || exit 0
test "$(df -T lr865/tmp | tail -1|awk '{ print $2 }')" = ext4
. ./run-tools/run_phase.sh
export GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=1 GOFLAGS="-p=1 -buildvcs=false" GOPROXY=off GOSUMDB=off
export AUDIT_INPUT_KEY="$(go version);$(uname -r);$(sha256sum lr865/screen.go);$GOMAXPROCS;ext4"
run_phase copy lr865/raw/copy.json go run lr865/screen.go "$r/lr865/tmp"
grep -q '"exact_copies": 42' lr865/raw/copy.json
grep -q '"short_exits": 4' lr865/raw/copy.json
printf '0\n' >lr865/run.exit
