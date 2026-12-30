#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume
base=/workspace/scratch/59970b1bf780
export PATH="$base/zs-dot.xdz0Ui/toolchain/go/bin:$PATH" GOCACHE=/tmp/zs-resume/cache TMPDIR="$base/zs-native-stage-tmp" PYTHONPATH="$base/zs-grib4376-lib/vendor:$base/zs-array2093-vendor" PYTHONDONTWRITEBYTECODE=1
exec 9>/tmp/native-stage-0329.lock;flock 9
test ! -f studies/4460/out/qualification.exit || exit 0
test "$(cat studies/4460/out/preflight.exit)" = 0
python studies/4374/acquire.py "$base/zs-grib4374"
w=$(mktemp -d "$TMPDIR/hdf4460.XXXXXX");trap 'rm -rf "$w"' EXIT
export ZS4407_INPUT="$w/actual" ZS4443_INPUT="$w/hdf" ZS4451_INPUT="$w/typed" ZS4446_INPUT="$w/upstream" ZS4461_INPUT="$w/ranked"
python studies/4376/acquire.py "$base/zs-grib4376-lib" > "$w/wheels.txt";cmp studies/4376/out/acquire.txt "$w/wheels.txt"
python studies/4407/producer.py "$base/zs-grib4374" "$ZS4407_INPUT" > "$w/actual.json";cmp studies/4407/out/result.json "$w/actual.json"
python studies/4443/producer.py "$ZS4407_INPUT" "$ZS4443_INPUT" > "$w/hdf.json";cmp studies/4443/out/result.json "$w/hdf.json"
python studies/4451/producer.py "$ZS4407_INPUT" "$ZS4451_INPUT" > "$w/typed.json";cmp studies/4451/out/result.json "$w/typed.json"
python studies/4446/acquire.py "$ZS4446_INPUT" > "$w/upstream.txt";cmp studies/4446/out/acquire.txt "$w/upstream.txt"
python studies/4446/reference.py "$ZS4446_INPUT" > "$w/upstream-ref.json";cmp studies/4446/out/result.json "$w/upstream-ref.json"
python studies/4459/reference.py "$ZS4443_INPUT" "$ZS4451_INPUT" "$ZS4446_INPUT" > "$w/ref.json";cmp studies/4459/out/result.json "$w/ref.json"
python studies/4461/producer.py "$ZS4407_INPUT" "$ZS4461_INPUT" > "$w/ranked.json";cmp studies/4461/out/result.json "$w/ranked.json"
python studies/4462/reference.py "$ZS4461_INPUT" > "$w/ranked-ref.json";cmp studies/4462/out/result.json "$w/ranked-ref.json"
blob=1baf52aba7b0f17a40d9b176629462465becff13;test "$(git hash-object /tmp/zs-base235/zeros3.go)" = "$blob"
python studies/4460/materialize.py /tmp/zs-base235/zeros3.go
bash recovery-support/qualify-independent-large-holdout-granular-resume-20261229.sh /tmp/zs-base235/zeros3.go "$blob" studies/4460 '^TestBacklogNativeHDF5Legacy(Rank)?4460$' producer_guard235_test.go owner_helpers1467_test.go studies/4460/out
