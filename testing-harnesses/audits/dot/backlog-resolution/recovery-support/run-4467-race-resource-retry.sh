#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume
base=/workspace/scratch/59970b1bf780
export PATH="$base/zs-dot.xdz0Ui/toolchain/go/bin:$PATH" GOCACHE=/tmp/zs-resume/cache TMPDIR="$base/zs-native-stage-tmp" PYTHONPATH="$base/zs-grib4376-lib/vendor:$base/zs-array2093-vendor" PYTHONDONTWRITEBYTECODE=1
exec 9>/tmp/native-stage-0329.lock;flock 9
test ! -f studies/4467/out/qualification.exit || exit 0
# Only retry the witnessed compiler process resource failure; preserve all original receipts.
out=studies/4467/out
test "$(cat "$out/build.exit")" = 0
test "$(cat "$out/panel.exit")" = 0
test "$(cat "$out/producer-update.exit")" = 0
if test -f "$out/race-build.exit" && test "$(cat "$out/race-build.exit")" != 0; then
  test "$(cat "$out/race-build.exit")" = 1
  grep -Fq 'compile: signal: killed' "$out/race-build.txt"
  test ! -e "$out/race-build-resource-failed.exit"
  cp "$out/race-build.exit" "$out/race-build-resource-failed.exit"
  cp "$out/race-build.txt" "$out/race-build-resource-failed.txt"
  rm -- "$out/race-build.exit" "$out/race-build.txt"
fi
export GOMAXPROCS=1 GOGC=25

test "$(cat studies/4460/out/qualification.exit)" = 0
test "$(cat studies/4467/out/preflight.exit)" = 0
python studies/4374/acquire.py "$base/zs-grib4374"
w=$(mktemp -d "$TMPDIR/hdf4467.XXXXXX");trap 'rm -rf "$w"' EXIT
export ZS4407_INPUT="$w/actual" ZS4443_INPUT="$w/hdf" ZS4451_INPUT="$w/typed" ZS4446_INPUT="$w/upstream" ZS4461_INPUT="$w/ranked" ZS4463_INPUT="$w/modern" ZS4465_INPUT="$w/paged"
python studies/4376/acquire.py "$base/zs-grib4376-lib" > "$w/wheels.txt";cmp studies/4376/out/acquire.txt "$w/wheels.txt"
python studies/4407/producer.py "$base/zs-grib4374" "$ZS4407_INPUT" > "$w/actual.json";cmp studies/4407/out/result.json "$w/actual.json"
python studies/4443/producer.py "$ZS4407_INPUT" "$ZS4443_INPUT" > "$w/hdf.json";cmp studies/4443/out/result.json "$w/hdf.json"
python studies/4451/producer.py "$ZS4407_INPUT" "$ZS4451_INPUT" > "$w/typed.json";cmp studies/4451/out/result.json "$w/typed.json"
python studies/4446/acquire.py "$ZS4446_INPUT" > "$w/upstream.txt";cmp studies/4446/out/acquire.txt "$w/upstream.txt"
python studies/4446/reference.py "$ZS4446_INPUT" > "$w/upstream-ref.json";cmp studies/4446/out/result.json "$w/upstream-ref.json"
python studies/4459/reference.py "$ZS4443_INPUT" "$ZS4451_INPUT" "$ZS4446_INPUT" > "$w/ref.json";cmp studies/4459/out/result.json "$w/ref.json"
python studies/4461/producer.py "$ZS4407_INPUT" "$ZS4461_INPUT" > "$w/ranked.json";cmp studies/4461/out/result.json "$w/ranked.json"
python studies/4462/reference.py "$ZS4461_INPUT" > "$w/ranked-ref.json";cmp studies/4462/out/result.json "$w/ranked-ref.json"
python studies/4463/producer.py "$ZS4407_INPUT" "$ZS4463_INPUT" > "$w/modern.json";cmp studies/4463/out/result.json "$w/modern.json"
python studies/4464/reference.py "$ZS4463_INPUT" > "$w/modern-ref.json";cmp studies/4464/out/result.json "$w/modern-ref.json"
python studies/4465/producer.py "$ZS4407_INPUT" "$ZS4465_INPUT" > "$w/paged.json";cmp studies/4465/out/result.json "$w/paged.json"
python studies/4466/reference.py "$ZS4465_INPUT" > "$w/paged-ref.json";cmp studies/4466/out/result.json "$w/paged-ref.json"
cp /tmp/zs-base235/zeros3.go "$w/zeros3.go";(cd "$w";patch --fuzz=0 -p1 </tmp/zs-resume/studies/4460/out/candidate.patch)
blob=$(cat studies/4460/out/final-engine.txt);test "$(git hash-object "$w/zeros3.go")" = "$blob"
python studies/4467/materialize.py "$w/zeros3.go"
# Recover the exact post-producer prefix from the explicitly provisional checkpoint.
if test ! -f "$out/candidate.patch";then
 test "$(git hash-object "$out/provisional-prefix.patch")" = e281204f27868f74d69962d9d3b1a0a7f93b69bd
 cp "$out/provisional-prefix.patch" "$out/candidate.patch"
fi
test "$(git hash-object "$out/candidate.patch")" = e281204f27868f74d69962d9d3b1a0a7f93b69bd
bash recovery-support/qualify-independent-large-holdout-granular-resume-20261229.sh "$w/zeros3.go" "$blob" studies/4467 '^TestBacklogNativeHDF5(Legacy(Rank)?4460|Modern4467)$' producer_guard235_test.go owner_helpers1467_test.go studies/4467/out
