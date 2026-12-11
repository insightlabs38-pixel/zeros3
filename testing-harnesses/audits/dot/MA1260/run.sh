#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";d=$(dirname "$PWD")
exec 9>native-stage-0329.lock;flock -w 1200 9
buildtmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)"
trap 'rm -rf -- "$buildtmp"' EXIT
export GOTMPDIR="$buildtmp" GOMAXPROCS=2 GOTOOLCHAIN=local GOFLAGS="-p=1 -buildvcs=false" GOCACHE="$d/cache"
export PATH="$d/toolchain/go/bin:$PATH"
. ./recovery-df67/audit/run-tools/run_phase.sh
export AUDIT_INPUT_KEY="$(go version);$(sha256sum ma1260/{lease,lease_test}.go)"
run_phase focused ma1260/raw/focused.log go test -race -v -count=8 -timeout=60s ma1260/lease.go ma1260/lease_test.go
test "$(grep -c '^--- PASS:' ma1260/raw/focused.log)" = 16
printf '0
' >ma1260/run.exit
