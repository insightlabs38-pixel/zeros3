#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume
base=/workspace/scratch/59970b1bf780
export PATH="$base/zs-dot.xdz0Ui/toolchain/go/bin:$PATH" GOCACHE=/tmp/zs-resume/cache TMPDIR="$base/zs-native-stage-tmp" PYTHONDONTWRITEBYTECODE=1
exec 9>/tmp/native-stage-0329.lock;flock 9
test ! -f studies/4183/out/qualification.exit || exit 0
test "$(cat studies/4182/out/qualification.exit)" = 0
test "$(cat studies/4183/out/preflight.exit)" = 0
bash studies/4178/acquire.sh "$base/zs-fits4178"
w=$(mktemp -d "$TMPDIR/fits4183.XXXXXX");trap 'rm -rf "$w"' EXIT
export ZS4182_FIXTURES="$w"
python studies/4182/reference.py "$base/zs-fits4178" "$w" > "$w/actual.json";cmp studies/4182/out/fixture-manifest.json "$w/actual.json"
python studies/4182/control.py "$w" > "$w/control.json";cmp studies/4182/out/control-manifest.json "$w/control.json"
blob=1baf52aba7b0f17a40d9b176629462465becff13;test "$(git hash-object /tmp/zs-base235/zeros3.go)" = "$blob"
python studies/4183/materialize.py /tmp/zs-base235/zeros3.go
bash recovery-support/qualify-independent-large-holdout-granular-resume-20261229.sh /tmp/zs-base235/zeros3.go "$blob" studies/4183 '^TestBacklogNativeFITSRice4183$' producer_guard235_test.go owner_helpers1467_test.go studies/4183/out
