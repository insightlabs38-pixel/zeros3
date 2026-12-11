#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/.."
d="$(dirname "$PWD")"
base=recovery-df7172/src/zeros3.go
test "$(git hash-object "$base")" = 6eacd949501922ae8a80a1a84cfdabaf6434440a
python3 ma1537/generate.py "$base"
cp ma1537/estimator_test.go ma1537/src/
export PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=600MiB GOTOOLCHAIN=local GOCACHE="$d/cache" GO111MODULE=off
cd ma1537/src
go test -v -run '^TestMA1537' -count=1 | tee ../raw/focused.log
test "$(grep -c '^--- PASS' ../raw/focused.log)" = 3
test "$(grep -c 'MA1537 overlap fixture=' ../raw/focused.log)" = 8
printf '0\n' >../run.exit
