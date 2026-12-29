#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume
base=/workspace/scratch/59970b1bf780
export PATH="$base/zs-dot.xdz0Ui/toolchain/go/bin:$PATH" GOCACHE=/tmp/zs-resume/cache TMPDIR="$base/zs-native-stage-tmp"
exec 9>/tmp/native-stage-0329.lock;flock 9
if test -f studies/3801/out/qualification.exit;then exit 0;fi
for n in 3779 3782 3786 3790;do if test -f "studies/$n/out/qualification.exit";then exit 0;fi;done
out=/tmp/zs-resume/studies/3801/out
w=$(mktemp -d "$TMPDIR/refs3801.XXXXXX");trap 'rm -rf "$w"' EXIT
mkdir "$w/src" "$w/run"
blob=1baf52aba7b0f17a40d9b176629462465becff13;test "$(git hash-object /tmp/zs-base235/zeros3.go)" = "$blob"
# Independent fixture prep is the same as each original reference runner.
for n in 3490 3780 3747;do bash recovery-support/restore-actual-3780-training-and-3747-wal.sh "$n";done
python studies/3781/reference.py "$base/zs-training3780-a" studies/3780/out/producer.json "$base/zs-checkpoint3781-a" >"$w/3782.json";cmp studies/3781/out/result.json "$w/3782.json"
python studies/3786/producer.py "$base/zs-wal3747" studies/3747/out/producer.json "$base/zs-redacted3786-a" >"$w/3786.json";cmp studies/3786/out/producer.json "$w/3786.json"
python studies/3789/producer.py "$base/zs-wal3747/base" "$base/zs-chain3789-a" >"$w/3790.json";cmp studies/3789/out/producer.json "$w/3790.json"
cp /tmp/zs-base235/zeros3.go "$w/src/zeros3.go"
cp owner_helpers1467_test.go "$w/src/owner_helpers_test.go"
for n in 3779 3782 3786 3790;do cp "studies/$n/regression_test.go" "$w/src/ref${n}_test.go";cmp "studies/$n/regression_test.go" "$w/src/ref${n}_test.go";done
sha256sum /tmp/zs-base235/zeros3.go owner_helpers1467_test.go studies/3779/regression_test.go studies/3782/regression_test.go studies/3786/regression_test.go studies/3790/regression_test.go >"$out/inputs.sha256"
export GOTOOLCHAIN=local GOPROXY=off GOMAXPROCS="${GOMAXPROCS:-2}" GOGC="${GOGC:-35}" GOTMPDIR="$w/run"
cd "$w/src";go version >"$out/go-version.txt";status=0;start=$(date +%s)
go test -c -o "$w/test" *.go >"$out/build.txt" 2>&1 || status=$?
printf '%s\n' "$status" >"$out/build.exit";printf '%s\n' "$(( $(date +%s)-start ))" >"$out/build-seconds.txt"
if test "$status" != 0;then printf '%s\n' "$status" >"$out/qualification.exit";exit "$status";fi
sha256sum "$w/test"|cut -d' ' -f1 >"$out/test-binary.sha256"
overall=0
for pair in '3779:^TestBacklogNativeCheckpointParityCapture3779$' '3782:^TestBacklogNativeCheckpointClosure3782$' '3786:^TestBacklogNativeSelectedDescendants3786$' '3790:^TestBacklogNativeActualVolumeHistory3790$';do
 n=${pair%%:*};regex=${pair#*:};o="/tmp/zs-resume/studies/$n/out"
 cp "$out/build.txt" "$out/build.exit" "$out/go-version.txt" "$out/inputs.sha256" "$out/test-binary.sha256" "$o/"
 printf '%s\n' "$regex" >"$o/individual-selection.txt"
 status=0;GOGC=90 "$w/test" -test.run "$regex" -test.v -test.timeout=15m >"$o/panel.txt" 2>&1 || status=$?
 if test "$status" = 0 && { ! grep -q '^=== RUN ' "$o/panel.txt" || ! grep -q '^--- PASS: ' "$o/panel.txt"; };then status=125;fi
 printf '%s\n' "$status" >"$o/panel.exit";cmp /tmp/zs-base235/zeros3.go zeros3.go;printf '%s\n' "$status" >"$o/qualification.exit"
 if test "$status" != 0;then overall=1;fi
done
printf '%s\n' "$overall" >"$out/qualification.exit";exit "$overall"
