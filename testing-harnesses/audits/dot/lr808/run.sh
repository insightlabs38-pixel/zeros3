#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/.."
r="$PWD"; d="$(dirname "$r")"
exec 9>native-stage-0329.lock;flock -w 3600 9
test ! -f lr808/run.exit || exit 0
. ./run-tools/run_phase.sh
export GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOFLAGS="-p=1 -buildvcs=false"
sha256sum -c ma2777/raw/archive-input.sha256
export LR808_TMP="$r/lr808/tmp"
mkdir -p "$LR808_TMP"
export AUDIT_INPUT_KEY="$(go version);$(sha256sum lr808/layout.go);$GOMAXPROCS"
run_phase layout lr808/raw/layout.log go run lr808/layout.go lr803/fixture/libarchive-3.8.{7,8,9}.tar.gz
printf '0\n' >lr808/run.exit
