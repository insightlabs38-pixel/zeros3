#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume
base=/workspace/scratch/59970b1bf780
export PATH="$base/zs-dot.xdz0Ui/toolchain/go/bin:$PATH" GOCACHE=/tmp/zs-resume/cache TMPDIR="$base/zs-native-stage-tmp" PYTHONPATH="$base/zs-grib4376-lib/vendor:$base/zs-array2093-vendor" PYTHONDONTWRITEBYTECODE=1
exec 9>/tmp/native-stage-0329.lock;flock 9
test ! -f studies/4504/out/qualification.exit || exit 0
test "$(cat studies/4501/out/qualification.exit)" = 0
test "$(cat studies/4504/out/preflight.exit)" = 0
python studies/4374/acquire.py "$base/zs-grib4374"
w=$(mktemp -d "$TMPDIR/hdf4504.XXXXXX");trap 'rm -rf "$w"' EXIT
export ZS4407_INPUT="$w/actual" ZS4443_INPUT="$w/hdf" ZS4451_INPUT="$w/typed" ZS4446_INPUT="$w/upstream" ZS4461_INPUT="$w/ranked" ZS4463_INPUT="$w/modern" ZS4465_INPUT="$w/paged" ZS4468_INPUT="$w/btree" ZS4471_INPUT="$w/ea" ZS4474_INPUT="$w/groups" ZS4477_INPUT="$w/large-groups" ZS4480_INPUT="$w/collision" ZS4484_INPUT="$w/filters" ZS4490_INPUT="$w/scale-controls" ZS4493_INPUT="$w/original-hdf" ZS4499_INPUT="$w/nbit" ZS4502_INPUT="$w/recursive-nbit"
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
python studies/4474/producer.py "$ZS4407_INPUT" "$ZS4474_INPUT" > "$w/groups.json";cmp studies/4474/out/result.json "$w/groups.json"
python studies/4475/reference.py "$ZS4474_INPUT" > "$w/groups-ref.json";cmp studies/4475/out/result.json "$w/groups-ref.json"
python studies/4477/producer.py "$ZS4407_INPUT" "$ZS4477_INPUT" > "$w/large-groups.json";cmp studies/4477/out/result.json "$w/large-groups.json"
python studies/4478/reference.py "$ZS4477_INPUT" > "$w/large-groups-ref.json";cmp studies/4478/out/result.json "$w/large-groups-ref.json"
python studies/4480/producer.py "$ZS4407_INPUT" "$ZS4480_INPUT" > "$w/collision.json";cmp studies/4480/out/result.json "$w/collision.json"
python studies/4481/reference.py "$ZS4480_INPUT" > "$w/collision-ref.json";cmp studies/4481/out/result.json "$w/collision-ref.json"
python studies/4484/producer.py "$ZS4407_INPUT" "$ZS4484_INPUT" > "$w/filters.json";cmp studies/4484/out/result.json "$w/filters.json"
python studies/4485/reference.py "$ZS4484_INPUT" > "$w/filter-ref.json";cmp studies/4485/out/result.json "$w/filter-ref.json"
python studies/4487/reference.py "$ZS4484_INPUT" > "$w/pipeline-ref.json";cmp studies/4487/out/result.json "$w/pipeline-ref.json"
python studies/4489/reference.py "$ZS4484_INPUT" > "$w/scale-ref.json";cmp studies/4489/out/result.json "$w/scale-ref.json"
python studies/4490/producer.py "$ZS4407_INPUT" "$ZS4490_INPUT" > "$w/scale-controls.json";cmp studies/4490/out/result.json "$w/scale-controls.json"
python studies/4491/reference.py "$ZS4490_INPUT" > "$w/scale-controls-ref.json";cmp studies/4491/out/result.json "$w/scale-controls-ref.json"
python studies/4493/acquire.py "$ZS4493_INPUT" > "$w/original-hdf.json";cmp studies/4493/out/source.json "$w/original-hdf.json"
python studies/4494/reference.py "$ZS4493_INPUT" > "$w/original-filter.json";cmp studies/4494/out/result.json "$w/original-filter.json"
python studies/4499/producer.py "$ZS4407_INPUT" "$ZS4499_INPUT" > "$w/nbit.json";cmp studies/4499/out/result.json "$w/nbit.json"
python studies/4500/reference.py "$ZS4499_INPUT" > "$w/nbit-ref.json";cmp studies/4500/out/result.json "$w/nbit-ref.json"
python studies/4502/producer.py "$ZS4407_INPUT" "$ZS4502_INPUT" > "$w/recursive-nbit.json";cmp studies/4502/out/result.json "$w/recursive-nbit.json"
python studies/4503/reference.py "$ZS4502_INPUT" > "$w/recursive-nbit-ref.json";cmp studies/4503/out/result.json "$w/recursive-nbit-ref.json"
cp /tmp/zs-base235/zeros3.go "$w/zeros3.go";(cd "$w";patch --fuzz=0 -p1 </tmp/zs-resume/studies/4460/out/candidate.patch;patch --fuzz=0 -p1 </tmp/zs-resume/studies/4467/out/candidate.patch;patch --fuzz=0 -p1 </tmp/zs-resume/studies/4470/out/candidate.patch;patch --fuzz=0 -p1 </tmp/zs-resume/studies/4473/out/candidate.patch;patch --fuzz=0 -p1 </tmp/zs-resume/studies/4476/out/candidate.patch;patch --fuzz=0 -p1 </tmp/zs-resume/studies/4479/out/candidate.patch;patch --fuzz=0 -p1 </tmp/zs-resume/studies/4486/out/candidate.patch;patch --fuzz=0 -p1 </tmp/zs-resume/studies/4488/out/candidate.patch;patch --fuzz=0 -p1 </tmp/zs-resume/studies/4492/out/candidate.patch;patch --fuzz=0 -p1 </tmp/zs-resume/studies/4501/out/candidate.patch)
blob=$(cat studies/4501/out/final-engine.txt);test "$(git hash-object "$w/zeros3.go")" = "$blob"
python studies/4504/materialize.py "$w/zeros3.go"
bash recovery-support/qualify-independent-large-holdout-granular-resume-20261229.sh "$w/zeros3.go" "$blob" studies/4504 '^TestBacklogNativeHDF5(NBit4501|RecursiveNBit4504)$' producer_guard235_test.go owner_helpers1467_test.go studies/4504/out
