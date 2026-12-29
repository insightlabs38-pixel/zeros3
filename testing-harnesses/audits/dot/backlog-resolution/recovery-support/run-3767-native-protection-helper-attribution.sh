#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume
base=/workspace/scratch/59970b1bf780
export PATH="$base/zs-dot.xdz0Ui/toolchain/go/bin:$PATH" GOCACHE=/tmp/zs-resume/cache TMPDIR="$base/zs-native-stage-tmp"
exec 9>/tmp/native-stage-0329.lock;flock 9
if test -f studies/3767/out/qualification.exit;then exit 0;fi
w=$(mktemp -d "$TMPDIR/prot3767.XXXXXX");trap 'rm -rf "$w"' EXIT
test "$(git hash-object /tmp/zs-base235/zeros3.go)" = 1baf52aba7b0f17a40d9b176629462465becff13
cp /tmp/zs-base235/zeros3.go "$w/zeros3.go";(cd "$w";patch --fuzz=0 -p1 </tmp/zs-resume/studies/3767/instrument.patch)
blob=$(git hash-object "$w/zeros3.go");printf '%s\n' "$blob" > studies/3767/out/instrumented-engine.txt
# Reuse exactly the 3715 reference private alternate encoders as test-only helpers.
cp studies/3715/stock_oracle_test.go studies/3767/stock_oracle_test.go
bash recovery-support/qualify-reference.single-20261226T1617.sh "$w/zeros3.go" "$blob" studies/3767 '^TestBacklogProtectionHelperAttribution3767$' owner_helpers1467_test.go studies/3767/out
