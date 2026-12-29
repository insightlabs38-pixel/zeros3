#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume
base=/workspace/scratch/59970b1bf780
export PATH="$base/zs-dot.xdz0Ui/toolchain/go/bin:$PATH" GOCACHE=/tmp/zs-resume/cache TMPDIR="$base/zs-native-stage-tmp"
exec 9>/tmp/native-stage-0329.lock;flock 9
if test -f studies/3882/out/qualification.exit;then exit 0;fi
test "$(cat studies/3843/out/qualification.exit)" = 0
test "$(cat studies/3874/out/qualification.exit)" = 0
w=$(mktemp -d "$TMPDIR/tree3882.XXXXXX");trap 'rm -rf "$w"' EXIT
cp /tmp/zs-base235/zeros3.go "$w/zeros3.go";(cd "$w";patch --fuzz=0 -p1 </tmp/zs-resume/studies/3843/out/candidate.patch)
blob=ca1a363373adc0d0db39cecd60043d42be78375d;test "$(git hash-object "$w/zeros3.go")" = "$blob"
python studies/3882/materialize.py "$w/zeros3.go";test "$(git hash-object studies/3882/native.patch)" = 173e19fa242d0345f6afed1f7117e768df46b6bd
cmp studies/3882/stock_oracle_test.go studies/3874/regression_test.go
bash recovery-support/qualify-independent-large-holdout-granular-resume-20261229.sh "$w/zeros3.go" "$blob" studies/3882 '^TestBacklogNative(FinalExtentPage3861|WideRemove3821|PagedRemoveFault3843|ClosedExtentDeletion3882)$' producer_guard235_test.go owner_helpers1467_test.go studies/3882/out
