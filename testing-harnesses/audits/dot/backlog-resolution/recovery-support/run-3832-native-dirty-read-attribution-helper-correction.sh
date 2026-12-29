#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume
base=/workspace/scratch/59970b1bf780
export PATH="$base/zs-dot.xdz0Ui/toolchain/go/bin:$PATH" GOCACHE=/tmp/zs-resume/cache TMPDIR="$base/zs-native-stage-tmp"
exec 9>/tmp/native-stage-0329.lock;flock 9
if test -f studies/3832/out/qualification.exit;then exit 0;fi
test "$(cat studies/3764/out/qualification.exit)" = 0
w=$(mktemp -d "$TMPDIR/dirty3832.XXXXXX");trap 'rm -rf "$w"' EXIT
cp /tmp/zs-base235/zeros3.go "$w/zeros3.go";(cd "$w";patch --fuzz=0 -p1 </tmp/zs-resume/studies/3764/out/candidate.patch)
test "$(git hash-object "$w/zeros3.go")" = "$(cat studies/3764/out/final-engine.txt)"
python studies/3832/instrument.py "$w/zeros3.go"
(cd "$w";patch --fuzz=0 -p1 </tmp/zs-resume/studies/3832/instrument.patch)
blob=$(git hash-object "$w/zeros3.go");test "$blob" = "$(cat studies/3800/out/instrument-engine.txt)";echo "$blob" >studies/3832/out/instrument-engine.txt
bash recovery-support/restore-actual-3780-training-and-3747-wal.sh 3747
cmp studies/3800/regression_test.go studies/3832/regression_test.go
cmp studies/3800/stock_oracle_test.go studies/3832/stock_oracle_test.go
# Generic reference harness already copies stock_oracle_test.go.
bash recovery-support/qualify-reference.single-20261226T1617.sh "$w/zeros3.go" "$blob" studies/3832 '^TestBacklogNativeDirtyReadAttribution3800$' owner_helpers1467_test.go studies/3832/out
