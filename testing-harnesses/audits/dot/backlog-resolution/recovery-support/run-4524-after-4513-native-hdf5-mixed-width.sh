#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume
base=/workspace/scratch/59970b1bf780
export PATH="$base/zs-dot.xdz0Ui/toolchain/go/bin:$PATH" GOCACHE=/tmp/zs-resume/cache TMPDIR="$base/zs-native-stage-tmp" PYTHONPATH="$base/zs-grib4376-lib/vendor:$base/zs-array2093-vendor" PYTHONDONTWRITEBYTECODE=1
exec 9>/tmp/native-stage-0329.lock;flock 9
test ! -f studies/4524/out/qualification.exit || exit 0
test "$(cat studies/4513/out/qualification.exit)" = 0
test "$(cat studies/4524/out/preflight.exit)" = 0
python studies/4374/acquire.py "$base/zs-grib4374"
w=$(mktemp -d "$TMPDIR/hdf4524.XXXXXX");trap 'rm -rf "$w"' EXIT
export ZS4407_INPUT="$w/actual" ZS4443_INPUT="$w/hdf" ZS4451_INPUT="$w/typed" ZS4446_INPUT="$w/upstream" ZS4461_INPUT="$w/ranked" ZS4463_INPUT="$w/modern" ZS4465_INPUT="$w/paged" ZS4468_INPUT="$w/btree" ZS4471_INPUT="$w/ea" ZS4508_INPUT="$w/userblock" ZS4511_INPUT="$w/width4" ZS4514_INPUT="$w/width4btree" ZS4522_INPUT="$w/mixedwidth"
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
python studies/4468/producer.py "$ZS4407_INPUT" "$ZS4468_INPUT" > "$w/btree.json";cmp studies/4468/out/result.json "$w/btree.json"
python studies/4469/reference.py "$ZS4463_INPUT" "$ZS4468_INPUT" > "$w/btree-ref.json";cmp studies/4469/out/result.json "$w/btree-ref.json"
python studies/4471/producer.py "$ZS4407_INPUT" "$ZS4471_INPUT" > "$w/ea.json";cmp studies/4471/out/result.json "$w/ea.json"
python studies/4472/reference.py "$ZS4463_INPUT" "$ZS4471_INPUT" > "$w/ea-ref.json";cmp studies/4472/out/result.json "$w/ea-ref.json"
python studies/4508/producer.py "$ZS4407_INPUT" "$ZS4508_INPUT" > "$w/userblock.json";cmp studies/4508/out/result.json "$w/userblock.json"
python studies/4509/reference.py "$ZS4508_INPUT" > "$w/userblock-ref.json";cmp studies/4509/out/result.json "$w/userblock-ref.json"
python studies/4511/producer.py "$ZS4407_INPUT" "$ZS4511_INPUT" > "$w/width4.json";cmp studies/4511/out/result.json "$w/width4.json"
python studies/4512/reference.py "$ZS4511_INPUT" > "$w/width4-ref.json";cmp studies/4512/out/result.json "$w/width4-ref.json"
python studies/4514/producer.py "$ZS4407_INPUT" "$ZS4514_INPUT" > "$w/width4btree.json";cmp studies/4514/out/result.json "$w/width4btree.json"
python studies/4515/reference.py "$ZS4514_INPUT" > "$w/width4btree-ref.json";cmp studies/4515/out/result.json "$w/width4btree-ref.json"
python studies/4522/producer.py "$ZS4407_INPUT" "$ZS4522_INPUT" > "$w/mixedwidth.json";cmp studies/4522/out/result.json "$w/mixedwidth.json"
python studies/4523/reference.py "$ZS4522_INPUT" > "$w/mixedwidth-ref.json";cmp studies/4523/out/result.json "$w/mixedwidth-ref.json"
cp /tmp/zs-base235/zeros3.go "$w/zeros3.go";(cd "$w";patch --fuzz=0 -p1 </tmp/zs-resume/studies/4460/out/candidate.patch;patch --fuzz=0 -p1 </tmp/zs-resume/studies/4467/out/candidate.patch;patch --fuzz=0 -p1 </tmp/zs-resume/studies/4470/out/candidate.patch;patch --fuzz=0 -p1 </tmp/zs-resume/studies/4473/out/candidate.patch;patch --fuzz=0 -p1 </tmp/zs-resume/studies/4510/out/candidate.patch;patch --fuzz=0 -p1 </tmp/zs-resume/studies/4513/out/candidate.patch)
blob=$(cat studies/4513/out/final-engine.txt);test "$(git hash-object "$w/zeros3.go")" = "$blob"
python studies/4524/materialize.py "$w/zeros3.go"
bash recovery-support/qualify-independent-large-holdout-granular-resume-20261229.sh "$w/zeros3.go" "$blob" studies/4524 '^TestBacklogNativeHDF5(Modern4467|BTree2_4470|EA4473|MixedWidth4524)$' producer_guard235_test.go owner_helpers1467_test.go studies/4524/out
