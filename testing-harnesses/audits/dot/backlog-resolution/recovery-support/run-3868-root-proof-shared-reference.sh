#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume
base=/workspace/scratch/59970b1bf780
export PATH="$base/zs-dot.xdz0Ui/toolchain/go/bin:$PATH" GOCACHE=/tmp/zs-resume/cache TMPDIR="$base/zs-native-stage-tmp"
exec 9>/tmp/native-stage-0329.lock;flock 9
if test -f studies/3868/out/qualification.exit;then exit 0;fi
if test -f studies/3866/out/qualification.exit || test -f studies/3867/out/qualification.exit;then exit 0;fi
test "$(cat studies/3840/out/qualification.exit)" = 0
blob=1baf52aba7b0f17a40d9b176629462465becff13;test "$(git hash-object /tmp/zs-base235/zeros3.go)" = "$blob"
cmp studies/3866/stock_oracle_test.go studies/3867/stock_oracle_test.go
w=$(mktemp -d "$TMPDIR/proof3868.XXXXXX");trap 'rm -rf "$w"' EXIT
if ! test -f "$base/zs-pq-wide-mixed3731/cols256-rg8-mixed.parquet";then PYTHONPATH="$base/zs-array2093-vendor" python studies/3731/producer.py "$base" >"$w/3731.json";cmp studies/3731/out/producer.json "$w/3731.json";fi
PYTHONPATH="$base/zs-array2093-vendor" python studies/3837/producer.py studies/3731/out/producer.json >"$w/3837.json";cmp studies/3837/out/producer.json "$w/3837.json"
out=/tmp/zs-resume/studies/3868/out;mkdir -p "$out" "$w/src" "$w/run"
cp /tmp/zs-base235/zeros3.go "$w/src/zeros3.go"
cp owner_helpers1467_test.go "$w/src/owner_helpers_test.go"
cp studies/3866/regression_test.go "$w/src/batch_test.go"
cp studies/3866/stock_oracle_test.go "$w/src/stock_oracle_test.go"
cp studies/3867/scope_test.go.txt "$w/src/crossgen_test.go"
sha256sum /tmp/zs-base235/zeros3.go owner_helpers1467_test.go studies/3866/regression_test.go studies/3866/stock_oracle_test.go studies/3867/scope_test.go.txt >"$out/inputs.sha256"
export GOTOOLCHAIN=local GOPROXY=off GOMAXPROCS="${GOMAXPROCS:-2}" GOGC="${GOGC:-35}" GOTMPDIR="$w/run"
cd "$w/src";go version >"$out/go-version.txt";status=0;start=$(date +%s)
go test -c -o "$w/test" *.go >"$out/build.txt" 2>&1 || status=$?
printf '%s\n' "$status" >"$out/build.exit";printf '%s\n' "$(( $(date +%s)-start ))" >"$out/build-seconds.txt"
if test "$status" != 0;then printf '%s\n' "$status" >"$out/qualification.exit";exit "$status";fi
sha256sum "$w/test"|cut -d' ' -f1 >"$out/test-binary.sha256"
overall=0
for pair in '3866:^TestBacklogNativeBatchProof3866$' '3867:^TestBacklogNativeCrossGenerationProof3867$';do
 n=${pair%%:*};regex=${pair#*:};o="/tmp/zs-resume/studies/$n/out";mkdir -p "$o"
 cp "$out/build.txt" "$out/build.exit" "$out/go-version.txt" "$out/inputs.sha256" "$out/test-binary.sha256" "$o/"
 printf '%s\n' "$regex" > "$o/individual-selection.txt"
 status=0;GOGC=90 "$w/test" -test.run "$regex" -test.v -test.timeout=15m >"$o/panel.txt" 2>&1||status=$?
 if test "$status" = 0 && { ! grep -q '^=== RUN ' "$o/panel.txt" || ! grep -q '^--- PASS: ' "$o/panel.txt"; };then status=125;fi
 printf '%s\n' "$status" > "$o/panel.exit";cmp /tmp/zs-base235/zeros3.go zeros3.go;printf '%s\n' "$status" > "$o/qualification.exit"
 if test "$status" != 0;then overall=1;fi
done
printf '%s\n' "$overall" >"$out/qualification.exit";exit "$overall"
