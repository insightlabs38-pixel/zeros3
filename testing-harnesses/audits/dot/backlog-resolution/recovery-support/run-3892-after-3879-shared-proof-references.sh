#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume
base=/workspace/scratch/59970b1bf780
export PATH="$base/zs-dot.xdz0Ui/toolchain/go/bin:$PATH" GOCACHE=/tmp/zs-resume/cache TMPDIR="$base/zs-native-stage-tmp"
exec 9>/tmp/native-stage-0329.lock;flock 9
if test -f studies/3892/out/qualification.exit;then exit 0;fi
test "$(cat studies/3879/out/qualification.exit)" = 0
w=$(mktemp -d "$TMPDIR/proof3892.XXXXXX");trap 'rm -rf "$w"' EXIT
out=/tmp/zs-resume/studies/3892/out; mkdir -p "$out" "$w/src" "$w/run" "$w/range-bytes"
cp /tmp/zs-base235/zeros3.go "$w/src/zeros3.go";(cd "$w/src";patch --fuzz=0 -p1 </tmp/zs-resume/studies/3879/out/candidate.patch)
blob=39f23b51f7dbc387ef96eb8d8e50bbbd5c91baf7;test "$(git hash-object "$w/src/zeros3.go")" = "$blob"
PYTHONPATH="$base/zs-array2093-vendor" python studies/3837/producer.py studies/3731/out/producer.json >"$w/3837.json";cmp studies/3837/out/producer.json "$w/3837.json"
PYTHONPATH="$base/zs-array2093-vendor" python studies/3887/analyze.py studies/3837/out/producer.json studies/3886/out/result.json >"$w/3887.json";cmp studies/3887/out/result.json "$w/3887.json"
cp owner_helpers1467_test.go "$w/src/owner_helpers_test.go"
cp studies/3883/regression_test.go "$w/src/batching_test.go"
cp studies/3890/regression_test.go "$w/src/semantic_test.go"
sha256sum "$w/src/zeros3.go" owner_helpers1467_test.go studies/3883/regression_test.go studies/3890/regression_test.go studies/3890/receive.py studies/3887/out/result.json >"$out/inputs.sha256"
export GOTOOLCHAIN=local GOPROXY=off GOMAXPROCS="${GOMAXPROCS:-2}" GOGC="${GOGC:-35}" GOTMPDIR="$w/run" ZS3888_OUT="$w/range-bytes"
cd "$w/src";go version >"$out/go-version.txt";status=0;start=$(date +%s)
go test -c -o "$w/test" *.go >"$out/build.txt" 2>&1 || status=$?
echo "$status" >"$out/build.exit";echo "$(( $(date +%s)-start ))" >"$out/build-seconds.txt"
if test "$status" != 0;then echo "$status" >"$out/qualification.exit";exit "$status";fi
sha256sum "$w/test"|cut -d' ' -f1 >"$out/test-binary.sha256"
overall=0
for pair in '3883:^TestBacklogNativeBudgetPartition3883$' '3890:^TestBacklogNativeArrowProofTransport3890$';do
 n=${pair%%:*};regex=${pair#*:}
 top="/tmp/zs-resume/studies/$n/out";o="$top";if test "$n" = 3890;then o="$top/native";fi
 if test -f "$top/qualification.exit";then continue;fi
 mkdir -p "$o";cp "$out/build.txt" "$out/build.exit" "$out/go-version.txt" "$out/inputs.sha256" "$out/test-binary.sha256" "$o/"
 printf '%s\n' "$regex" >"$o/individual-selection.txt"
 status=0; GOGC=90 "$w/test" -test.run "$regex" -test.v -test.timeout=15m >"$o/panel.txt" 2>&1||status=$?
 if test "$status" = 0 && { ! grep -q '^=== RUN ' "$o/panel.txt" || ! grep -q '^--- PASS: ' "$o/panel.txt"; };then status=125;fi
 echo "$status" > "$o/panel.exit";echo "$status" > "$o/qualification.exit"
 if test "$n" = 3890 && test "$status" = 0;then
  cd /tmp/zs-resume
  PYTHONPATH="$base/zs-array2093-vendor" python studies/3890/receive.py studies/3887/out/result.json "$w/range-bytes" >"$top/receiver.json" 2>"$top/receiver.stderr" || status=$?
  if test "$status" = 0;then PYTHONPATH="$base/zs-array2093-vendor" python studies/3890/receive.py studies/3887/out/result.json "$w/range-bytes" >"$top/receiver-replay.json" 2>"$top/receiver-replay.stderr" || status=$?;fi
  if test "$status" = 0;then cmp "$top/receiver.json" "$top/receiver-replay.json" || status=$?;fi
  echo "$status" >"$top/receiver.exit";echo "$status" >"$top/qualification.exit"
  cd "$w/src"
 elif test "$n" = 3890;then echo "$status" >"$top/qualification.exit";fi
 if test "$status" != 0;then overall=1;fi
done
test "$(git hash-object "$w/src/zeros3.go")" = "$blob"
echo "$overall" >"$out/qualification.exit";exit "$overall"
