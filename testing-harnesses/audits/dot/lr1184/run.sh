#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/.."; root="$PWD"; d="$(dirname "$root")"
exec 7>resume-df123124-queue.lock; flock -w 3000 7
exec 8>resume-df103-current.lock; flock -w 3000 8
exec 9>native-stage-0329.lock; flock -w 3000 9
mkdir -p lr1184/raw
export GOCACHE="$d/cache" GOTOOLCHAIN=local GOMAXPROCS=2 PATH="$d/toolchain/go/bin:$PATH" GO111MODULE=off GOFLAGS="-p=1 -buildvcs=false"
. ./run-tools/run_phase.sh
cd lr1184
export AUDIT_INPUT_KEY="$(go version);$(sha256sum probe_test.go)"
run_phase digits raw/digits.log go test -v -bench '^BenchmarkLR1184$' -benchtime=100ms -count=5 -run '^TestLR1184Digits$' .
printf '0\n' >run.exit
