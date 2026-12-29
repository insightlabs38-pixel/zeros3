#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume
base=/workspace/scratch/59970b1bf780
export PATH="$base/zs-dot.xdz0Ui/toolchain/go/bin:$PATH" GOCACHE=/tmp/zs-resume/cache TMPDIR="$base/zs-native-stage-tmp"
exec 9>/tmp/native-stage-0329.lock;flock 9
if test -f studies/3906/out/qualification.exit;then exit 0;fi
test "$(cat studies/3897/out/qualification.exit)" = 0
w=$(mktemp -d "$TMPDIR/proof3906.XXXXXX");trap 'rm -rf "$w"' EXIT
cp /tmp/zs-base235/zeros3.go "$w/zeros3.go";(cd "$w";patch --fuzz=0 -p1 </tmp/zs-resume/studies/3879/out/candidate.patch;patch --fuzz=0 -p1 </tmp/zs-resume/studies/3897/out/candidate.patch)
blob=6cb42ba9af5475a364069c0703bad8e06034c517;test "$(git hash-object "$w/zeros3.go")" = "$blob"
PYTHONPATH="$base/zs-array2093-vendor" python studies/3837/producer.py studies/3731/out/producer.json >"$w/3837.json";cmp studies/3837/out/producer.json "$w/3837.json"
python studies/3906/materialize.py "$w/zeros3.go";test "$(git hash-object studies/3906/native.patch)" = 3b2da58cbe71317b853bc606e8c8136083e5d77b
cmp studies/3906/stock_oracle_test.go studies/3897/regression_test.go
bash recovery-support/qualify-independent-large-holdout-granular-resume-20261229.sh "$w/zeros3.go" "$blob" studies/3906 '^TestBacklogNative(ProofCollect3906|StreamingProofBatches3897)$' producer_guard235_test.go owner_helpers1467_test.go studies/3906/out
