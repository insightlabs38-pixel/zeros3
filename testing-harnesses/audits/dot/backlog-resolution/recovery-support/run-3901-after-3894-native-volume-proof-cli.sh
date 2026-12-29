#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume
base=/workspace/scratch/59970b1bf780
export PATH="$base/zs-dot.xdz0Ui/toolchain/go/bin:$PATH" GOCACHE=/tmp/zs-resume/cache TMPDIR="$base/zs-native-stage-tmp"
exec 9>/tmp/native-stage-0329.lock;flock 9
if test -f studies/3901/out/qualification.exit;then exit 0;fi
test "$(cat studies/3894/out/qualification.exit)" = 0
w=$(mktemp -d "$TMPDIR/proof3901.XXXXXX");trap 'rm -rf "$w"' EXIT
cp /tmp/zs-base235/zeros3.go "$w/zeros3.go";(cd "$w";patch --fuzz=0 -p1 </tmp/zs-resume/studies/3894/out/candidate.patch)
blob=daf01055b97f477305789470e4f7fd69468cace5;test "$(git hash-object "$w/zeros3.go")" = "$blob"
python studies/3901/materialize.py "$w/zeros3.go";test "$(git hash-object studies/3901/native.patch)" = bd9b708b76fb89732ce778d5dbbe8f592d6f9fa0
cmp studies/3901/stock_oracle_test.go studies/3894/regression_test.go
bash recovery-support/qualify-independent-large-holdout-granular-resume-20261229.sh "$w/zeros3.go" "$blob" studies/3901 '^TestBacklogNative(VolumeProofCLI3901|ExplicitVolumeProof3894)$' producer_guard235_test.go owner_helpers1467_test.go studies/3901/out
