#!/usr/bin/env bash
set -euo pipefail
d=${1:?scratch root};o="$d/ma562";prior="$d/ma559";top="$d/ma555"
exec 9>"$d/.small-native-compiler.lock";flock 9
export GOCACHE="$d/cache-resume" GOMAXPROCS=1 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local LR275_INPUT="$d/lr254/input"
go="$d/toolchain/go/bin/go"
for k in base native;do
 mkdir -p "$o/$k"
 test -s "$o/$k/zeros3.go" || cp -al "$prior/$k/." "$o/$k/"
 cd "$o/$k"
 if test "$k" = base;then sha256sum -c "$top/raw/source.sha256";else sha256sum -c "$prior/raw/source.sha256";fi
 cp "$o/code/ma562_real_optimizer_linux_test.go" .
 "$go" test -run '^TestMA562RealPlannerSketchParity$' -v -count=1 -timeout=210s >"$o/raw/$k.planner.log" 2>&1
done
python3 "$o/code/summarize.py" "$o/raw" >"$o/raw/summary.tsv"
