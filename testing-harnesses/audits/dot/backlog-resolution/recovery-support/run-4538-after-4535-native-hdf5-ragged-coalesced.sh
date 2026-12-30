#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume
base=/workspace/scratch/59970b1bf780
export PATH="$base/zs-dot.xdz0Ui/toolchain/go/bin:$PATH" GOCACHE=/tmp/zs-resume/cache TMPDIR="$base/zs-native-stage-tmp" PYTHONPATH="$base/zs-grib4376-lib/vendor:$base/zs-array2093-vendor" PYTHONDONTWRITEBYTECODE=1
exec 9>/tmp/native-stage-0329.lock;flock 9
test ! -f studies/4538/out/qualification.exit || exit 0
test "$(cat studies/4535/out/qualification.exit)" = 0
test "$(cat studies/4538/out/preflight.exit)" = 0
python studies/4374/acquire.py "$base/zs-grib4374"
w=$(mktemp -d "$TMPDIR/hdf4538.XXXXXX");trap 'rm -rf "$w"' EXIT
export ZS4407_INPUT="$w/actual" ZS4443_INPUT="$w/hdf" ZS4451_INPUT="$w/typed" ZS4446_INPUT="$w/upstream" ZS4461_INPUT="$w/ranked" ZS4463_INPUT="$w/modern" ZS4465_INPUT="$w/paged" ZS4516_INPUT="$w/old-original" ZS4517_INPUT="$w/dense" ZS4519_INPUT="$w/large-dense" ZS4529_INPUT="$w/vlen" ZS4532_INPUT="$w/vlen-rewrite" ZS4534_INPUT="$w/ragged"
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
python studies/4493/acquire.py "$ZS4516_INPUT" > "$w/original.txt";cmp studies/4493/out/source.json "$w/original.txt"
python studies/4494/reference.py "$ZS4516_INPUT" > "$w/original-ref.json";cmp studies/4494/out/result.json "$w/original-ref.json"
python studies/4516/reference.py "$ZS4516_INPUT" > "$w/dense-original.json";cmp studies/4516/out/result.json "$w/dense-original.json"
python studies/4517/producer.py "$ZS4407_INPUT" "$ZS4517_INPUT" > "$w/dense.json";cmp studies/4517/out/result.json "$w/dense.json"
python studies/4518/reference.py "$ZS4516_INPUT" "$ZS4517_INPUT" > "$w/dense-ref.json";cmp studies/4518/out/result.json "$w/dense-ref.json"
python studies/4519/producer.py "$ZS4407_INPUT" "$ZS4519_INPUT" > "$w/dense-large.json";cmp studies/4519/out/result.json "$w/dense-large.json"
python studies/4520/reference.py "$ZS4519_INPUT" > "$w/dense-large-ref.json";cmp studies/4520/out/result.json "$w/dense-large-ref.json"
python studies/4529/producer.py "$ZS4407_INPUT" "$ZS4529_INPUT" > "$w/vlen.json";cmp studies/4529/out/result.json "$w/vlen.json"
python studies/4530/reference.py "$ZS4529_INPUT" > "$w/vlen-ref.json";cmp studies/4530/out/result.json "$w/vlen-ref.json"
python studies/4532/producer.py "$ZS4407_INPUT" "$ZS4532_INPUT" > "$w/vlen-rewrite.json";cmp studies/4532/out/result.json "$w/vlen-rewrite.json"
python studies/4533/reference.py "$ZS4532_INPUT" > "$w/vlen-rewrite-ref.json";cmp studies/4533/out/result.json "$w/vlen-rewrite-ref.json"
python studies/4534/reference.py "$ZS4529_INPUT" "$ZS4532_INPUT" "$ZS4534_INPUT" > "$w/ragged.json";cmp studies/4534/out/result.json "$w/ragged.json"
python studies/4536/reference.py "$ZS4529_INPUT" "$ZS4532_INPUT" "$ZS4534_INPUT" > "$w/ragged-traffic.json";cmp studies/4536/out/result.json "$w/ragged-traffic.json"
python studies/4537/reference.py "$ZS4529_INPUT" "$ZS4532_INPUT" > "$w/ragged-coalesce.json";cmp studies/4537/out/result.json "$w/ragged-coalesce.json"
cp /tmp/zs-base235/zeros3.go "$w/zeros3.go";(cd "$w";patch --fuzz=0 -p1 </tmp/zs-resume/studies/4460/out/candidate.patch;patch --fuzz=0 -p1 </tmp/zs-resume/studies/4467/out/candidate.patch;patch --fuzz=0 -p1 </tmp/zs-resume/studies/4521/out/candidate.patch;patch --fuzz=0 -p1 </tmp/zs-resume/studies/4531/out/candidate.patch;patch --fuzz=0 -p1 </tmp/zs-resume/studies/4535/out/candidate.patch)
blob=$(cat studies/4535/out/final-engine.txt);test "$(git hash-object "$w/zeros3.go")" = "$blob"
python studies/4538/materialize.py "$w/zeros3.go"
bash recovery-support/qualify-independent-large-holdout-granular-resume-20261229.sh "$w/zeros3.go" "$blob" studies/4538 '^(TestBacklogNativeHDF5(Modern4467|Legacy4460|LegacyRank4460)|TestHDF5Dense4521|TestHDF5VLenNative4531|TestHDF5Ragged4535|TestHDF5RaggedCoalesced4538)$' producer_guard235_test.go owner_helpers1467_test.go studies/4538/out
