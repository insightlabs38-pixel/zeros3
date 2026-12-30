#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume
base=/workspace/scratch/59970b1bf780
export PATH="$base/zs-dot.xdz0Ui/toolchain/go/bin:$PATH" GOCACHE=/tmp/zs-resume/cache TMPDIR="$base/zs-native-stage-tmp" PYTHONPATH="$base/zs-grib4376-lib/vendor:$base/zs-array2093-vendor" PYTHONDONTWRITEBYTECODE=1
exec 9>/tmp/native-stage-0329.lock;flock 9
test ! -f studies/4453/out/qualification.exit || exit 0
test "$(cat studies/4445/out/qualification.exit)" = 0
test "$(cat studies/4453/out/preflight.exit)" = 0
python studies/4374/acquire.py "$base/zs-grib4374"
w=$(mktemp -d "$TMPDIR/h5sz4453.XXXXXX");trap 'rm -rf "$w"' EXIT
export ZS4407_INPUT="$w/actual" ZS4412_INPUT="$w/unsigned" ZS4415_INPUT="$w/profile" ZS4443_INPUT="$w/hdf5" ZS4446_INPUT="$w/upstream" ZS4451_INPUT="$w/typed"
python studies/4376/acquire.py "$base/zs-grib4376-lib" > "$w/wheels.txt";cmp studies/4376/out/acquire.txt "$w/wheels.txt"
python studies/4407/producer.py "$base/zs-grib4374" "$ZS4407_INPUT" > "$w/actual.json";cmp studies/4407/out/result.json "$w/actual.json"
python studies/4412/producer.py "$ZS4407_INPUT" "$ZS4412_INPUT" > "$w/unsigned.json";cmp studies/4412/out/result.json "$w/unsigned.json"
python studies/4415/producer.py "$ZS4407_INPUT" "$ZS4415_INPUT" > "$w/profile.json";cmp studies/4415/out/result.json "$w/profile.json"
python studies/4443/producer.py "$ZS4407_INPUT" "$ZS4443_INPUT" > "$w/hdf5.json";cmp studies/4443/out/result.json "$w/hdf5.json"
python studies/4444/reference.py "$ZS4443_INPUT" > "$w/szip.json";cmp studies/4444/out/result.json "$w/szip.json"
python studies/4446/acquire.py "$ZS4446_INPUT" > "$w/upstream.txt";cmp studies/4446/out/acquire.txt "$w/upstream.txt"
python studies/4446/reference.py "$ZS4446_INPUT" > "$w/upstream-ref.json";cmp studies/4446/out/result.json "$w/upstream-ref.json"
python studies/4447/reference.py "$ZS4446_INPUT" > "$w/upstream-code.json";cmp studies/4447/out/result.json "$w/upstream-code.json"
python studies/4451/producer.py "$ZS4407_INPUT" "$ZS4451_INPUT" > "$w/typed.json";cmp studies/4451/out/result.json "$w/typed.json"
python studies/4452/reference.py "$ZS4451_INPUT" > "$w/typed-code.json";cmp studies/4452/out/result.json "$w/typed-code.json"
cp /tmp/zs-base235/zeros3.go "$w/zeros3.go";(cd "$w";patch --fuzz=0 -p1 </tmp/zs-resume/studies/4414/out/candidate.patch;patch --fuzz=0 -p1 </tmp/zs-resume/studies/4417/out/candidate.patch;patch --fuzz=0 -p1 </tmp/zs-resume/studies/4445/out/candidate.patch)
blob=$(cat studies/4445/out/final-engine.txt);test "$(git hash-object "$w/zeros3.go")" = "$blob"
python studies/4453/materialize.py "$w/zeros3.go"
bash recovery-support/qualify-independent-large-holdout-granular-resume-20261229.sh "$w/zeros3.go" "$blob" studies/4453 '^TestBacklogNative(HDF5SZIP4445|HDF5SZIP64_4453)$' producer_guard235_test.go owner_helpers1467_test.go studies/4453/out
