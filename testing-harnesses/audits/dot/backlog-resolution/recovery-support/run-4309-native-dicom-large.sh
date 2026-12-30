#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume
base=/workspace/scratch/59970b1bf780
export PATH="$base/zs-dot.xdz0Ui/toolchain/go/bin:$PATH" GOCACHE=/tmp/zs-resume/cache TMPDIR="$base/zs-native-stage-tmp" PYTHONDONTWRITEBYTECODE=1
exec 9>/tmp/native-stage-0329.lock;flock 9
test ! -f studies/4309/out/qualification.exit || exit 0
test "$(cat studies/4309/out/preflight.exit)" = 0
w=$(mktemp -d "$TMPDIR/dicom4309.XXXXXX");trap 'rm -rf "$w"' EXIT
export ZS4296_INPUT="$base/zs-dicom4296" ZS4298_INPUT="$w/derived" ZS4308_INPUT="$base/zs-dicom4308"
python studies/4296/acquire.py "$ZS4296_INPUT" > "$w/wheel.sha";cmp studies/4296/out/wheel.sha "$w/wheel.sha"
export PYTHONPATH="$ZS4296_INPUT/vendor:$base/zs-array2093-vendor"
python studies/4297/reference.py "$ZS4296_INPUT" > "$w/original.json";cmp studies/4297/out/result.json "$w/original.json"
python studies/4298/producer.py "$ZS4296_INPUT" "$ZS4298_INPUT" > "$w/producer.json";cmp studies/4298/out/result.json "$w/producer.json"
python studies/4298/reference.py "$ZS4296_INPUT" "$ZS4298_INPUT" > "$w/derived.json";cmp studies/4298/out/physical.json "$w/derived.json"
python studies/4308/acquire.py "$ZS4296_INPUT" "$ZS4308_INPUT" > "$w/large-source.json";cmp studies/4308/out/source.json "$w/large-source.json"
python studies/4308/reference.py "$ZS4296_INPUT" "$ZS4308_INPUT" > "$w/large-ref.json";cmp studies/4308/out/result.json "$w/large-ref.json"
blob=1baf52aba7b0f17a40d9b176629462465becff13;test "$(git hash-object /tmp/zs-base235/zeros3.go)" = "$blob"
python studies/4309/materialize.py /tmp/zs-base235/zeros3.go
bash recovery-support/qualify-independent-large-holdout-granular-resume-20261229.sh /tmp/zs-base235/zeros3.go "$blob" studies/4309 '^TestBacklogNativeDICOM(Physical4299|Large4309)$' producer_guard235_test.go owner_helpers1467_test.go studies/4309/out
