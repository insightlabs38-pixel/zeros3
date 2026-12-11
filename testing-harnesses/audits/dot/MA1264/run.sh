#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";d=$(dirname "$PWD")
exec 9>native-stage-0329.lock;flock -w 1200 9
buildtmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)"
trap 'rm -rf -- "$buildtmp"' EXIT
export GOTMPDIR="$buildtmp" GOMAXPROCS=2 GOTOOLCHAIN=local GOFLAGS="-p=1 -buildvcs=false" GOCACHE="$d/cache"
export PATH="$d/toolchain/go/bin:$PATH"
test "$(cat ma1262/run.exit)" = 0
cp ma1262/{body,body_test}.go ma1264/
. ./recovery-df67/audit/run-tools/run_phase.sh
export AUDIT_INPUT_KEY="$(go version);$(sha256sum ma1264/{body,body_test,transport_test}.go)"
run_phase focused ma1264/raw/focused.log go test -race -v -count=12 -timeout=75s -run '^TestLocalTransportCancelsBlockedBody$' ma1264/body.go ma1264/body_test.go ma1264/transport_test.go
test "$(grep -c '^--- PASS:' ma1264/raw/focused.log)" = 12
printf '0\n' >ma1264/run.exit
