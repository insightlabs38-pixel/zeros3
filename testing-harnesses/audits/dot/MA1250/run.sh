#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";d=$(dirname "$PWD")
exec 9>native-stage-0329.lock;flock -w 1200 9
buildtmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)"
trap 'rm -rf -- "$buildtmp"' EXIT
export GOTMPDIR="$buildtmp"
export PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=1600MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local GOCACHE="$d/cache"
sha256sum -c lr430/raw/archives.sha256
. ./recovery-df67/audit/run-tools/run_phase.sh
export AUDIT_INPUT_KEY="$(go version);$(sha256sum ma1250/owners.go lr430/inputs/curl-8.14.1.tar.gz)"
run_phase isolated ma1250/raw/isolated.log go run ma1250/owners.go lr430/inputs/curl-8.14.1.tar.gz
test "$(grep -c '^size=' ma1250/raw/isolated.log)" = 120
printf '0\n' >ma1250/run.exit
