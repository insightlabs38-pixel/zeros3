#!/usr/bin/env bash
set -euo pipefail
d=${1:?scratch root};o="$d/ma563"; prior="$d/ma558"
test -s "$d/ma562/raw/base.planner.log"
exec 9>"$d/.small-native-compiler.lock";flock 9
export GOCACHE="$d/cache-resume" GOMAXPROCS=1 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local LR275_INPUT="$d/lr254/input"
mkdir -p "$o/native"
test -s "$o/native/zeros3.go" || cp -al "$prior/native/." "$o/native/"
cd "$o/native";sha256sum -c "$prior/raw/source.sha256"
cp "$d/ma562/code/ma562_real_optimizer_linux_test.go" .
"$d/toolchain/go/bin/go" test -run '^TestMA562RealPlannerSketchParity$/^region$' -v -count=1 -timeout=150s >"$o/raw/native.planner.log" 2>&1
python3 "$o/code/compare.py" "$d/ma562/raw/base.planner.log" "$o/raw/native.planner.log" >"$o/raw/summary.tsv"
