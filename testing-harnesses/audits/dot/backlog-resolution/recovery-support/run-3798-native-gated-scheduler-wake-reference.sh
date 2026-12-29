#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume
base=/workspace/scratch/59970b1bf780
export PATH="$base/zs-dot.xdz0Ui/toolchain/go/bin:$PATH" GOCACHE=/tmp/zs-resume/cache TMPDIR="$base/zs-native-stage-tmp"
exec 9>/tmp/native-stage-0329.lock;flock 9
if test -f studies/3798/out/qualification.exit;then exit 0;fi
test "$(cat studies/3750/out/qualification.exit)" = 0
w=$(mktemp -d "$TMPDIR/gated3798.XXXXXX");trap 'rm -rf "$w"' EXIT
cp /tmp/zs-base235/zeros3.go "$w/zeros3.go";(cd "$w";patch --fuzz=0 -p1 </tmp/zs-resume/studies/3749/native.patch)
gofmt -w "$w/zeros3.go";test "$(git hash-object "$w/zeros3.go")" = "$(cat studies/3749/out/raw-formatted.txt)"
(cd "$w";patch --fuzz=0 -p1 </tmp/zs-resume/studies/3750/instrument.patch)
test "$(git hash-object "$w/zeros3.go")" = "$(sed -n '2p' studies/3750/out/preflight.txt)"
python studies/3798/materialize.py "$w/zeros3.go"
(cd "$w";patch --fuzz=0 -p1 </tmp/zs-resume/studies/3798/instrument.patch)
blob=$(git hash-object "$w/zeros3.go");echo "$blob" >studies/3798/out/instrument-engine.txt
bash recovery-support/qualify-reference.single-20261226T1617.sh "$w/zeros3.go" "$blob" studies/3798 '^TestBacklogNativeOptimizerGatedEnvelope3798$|^TestBacklogActualOptimizerGatedWake3798$' owner_helpers1467_test.go studies/3798/out
