#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume
base=/workspace/scratch/59970b1bf780
export PATH="$base/zs-dot.xdz0Ui/toolchain/go/bin:$PATH" GOCACHE=/tmp/zs-resume/cache TMPDIR="$base/zs-native-stage-tmp" PYTHONDONTWRITEBYTECODE=1 ZS4325_INPUT="$base/zs-mseed4325"
exec 9>/tmp/native-stage-0329.lock;flock 9
test ! -f studies/4329/out/qualification.exit || exit 0
test "$(cat studies/4329/out/preflight.exit)" = 0
w=$(mktemp -d "$TMPDIR/mseed4329.XXXXXX");trap 'rm -rf "$w"' EXIT
python studies/4325/acquire.py "$ZS4325_INPUT" > "$w/acquire.txt";cmp studies/4325/out/acquire.txt "$w/acquire.txt"
python studies/4326/reference.py "$ZS4325_INPUT" > "$w/ref.json";cmp studies/4326/out/result.json "$w/ref.json"
export ZS4354_INPUT="$w/field-v3"
python studies/4352/acquire.py "$base/zs-mseed4352" > "$w/field-source.json";cmp studies/4352/out/source.json "$w/field-source.json"
python studies/4327/acquire.py "$base/zs-mseed4327" > "$w/field-wheel.sha";cmp studies/4327/out/wheel.sha "$w/field-wheel.sha"
PYTHONPATH="$base/zs-mseed4327/vendor:$base/zs-array2093-vendor" python studies/4354/produce.py "$base/zs-mseed4352/IU-ANMO-00-BHZ-20100227.mseed2" "$ZS4354_INPUT" > "$w/field-producer.json";cmp studies/4354/out/result.json "$w/field-producer.json"
python studies/4326/reference.py "$ZS4354_INPUT" > "$w/field-physical.json";cmp studies/4355/out/physical.json "$w/field-physical.json"

blob=1baf52aba7b0f17a40d9b176629462465becff13;test "$(git hash-object /tmp/zs-base235/zeros3.go)" = "$blob"
python studies/4329/materialize.py /tmp/zs-base235/zeros3.go
bash recovery-support/qualify-independent-large-holdout-granular-resume-20261229.sh /tmp/zs-base235/zeros3.go "$blob" studies/4329 '^TestBacklogNativeMiniSEED3(Physical4329|Field4355)$' producer_guard235_test.go owner_helpers1467_test.go studies/4329/out
