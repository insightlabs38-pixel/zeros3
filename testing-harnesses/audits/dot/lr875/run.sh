#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";r="$PWD";d="$(dirname "$PWD")"
exec 9>native-stage-0329.lock;flock -w 7200 9
test ! -f lr875/run.exit || exit 0
. ./run-tools/run_phase.sh
test "$(cat lr873/run.exit)" = 0
f="$r/lr873/tmp/layout-fixture"
test -d "$f/loose" && test -s "$f/all"
(
 cd "$f"
 sha256sum all tiny loose/*
) >lr875/raw/fixture-receipt.sha256
export GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=100 GOMEMLIMIT=800MiB
export AUDIT_INPUT_KEY="$(go version);$(sha256sum lr875/read.go lr875/raw/fixture-receipt.sha256);$GOMAXPROCS"
run_phase build lr875/raw/build.log go build -o lr875/tmp/read lr875/read.go
run_phase proof lr875/raw/proof.log lr875/tmp/read "$f"
test "$(grep -c '^LR875_RESULT' lr875/raw/proof.log)" = 16
python3 run-tools/compare-heldout-pairs.py lr875/raw/proof.log --tag LR875_RESULT --counts 16 --metrics alloc,cpu_ns,elapsed_ns --proof exact,payload_bytes --arms 1 >lr875/raw/paired.json
printf '0\n' >lr875/run.exit
