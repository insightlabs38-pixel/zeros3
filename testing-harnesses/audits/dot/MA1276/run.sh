#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";d=$(dirname "$PWD")
exec 9>native-stage-0329.lock;flock -w 1200 9
buildtmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)"
trap 'rm -rf -- "$buildtmp"' EXIT
export GOTMPDIR="$buildtmp"
export PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=1600MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local GOCACHE="$d/cache"
. ./recovery-df67/audit/run-tools/run_phase.sh
printf "kernel=%s filesystem=%s\n" "$(uname -r)" "$(stat -f -c %T ma1276/tmp)" >ma1276/raw/environment.txt
export AUDIT_INPUT_KEY="$(go version);$(sha256sum ma1276/cache.go)"
run_phase isolated ma1276/raw/isolated.log go run ma1276/cache.go
test "$(grep -c '^size=' ma1276/raw/isolated.log)" = 36
printf '0\n' >ma1276/run.exit
