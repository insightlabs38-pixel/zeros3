#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/.."
r="$PWD"; d="$(dirname "$r")"
exec 9>native-stage-0329.lock;flock -w 3600 9
test ! -f lr807/run.exit || exit 0
. ./run-tools/run_phase.sh
export GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOFLAGS="-p=1 -buildvcs=false"
sha256sum -c ma2777/raw/archive-input.sha256
export AUDIT_INPUT_KEY="$(go version);$(sha256sum lr807/fences.go);$GOMAXPROCS"
run_phase fences lr807/raw/fences.log go run lr807/fences.go lr803/fixture/libarchive-3.8.{7,8,9}.tar.gz
printf '0\n' >lr807/run.exit
