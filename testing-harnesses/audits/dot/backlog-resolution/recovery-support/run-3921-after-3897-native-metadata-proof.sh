#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume
base=/workspace/scratch/59970b1bf780
export PATH="$base/zs-dot.xdz0Ui/toolchain/go/bin:$PATH" GOCACHE=/tmp/zs-resume/cache TMPDIR="$base/zs-native-stage-tmp"
exec 9>/tmp/native-stage-0329.lock;flock 9
test ! -f studies/3921/out/qualification.exit || exit 0
test "$(cat studies/3908/out/qualification.exit)" = 0
w=$(mktemp -d "$TMPDIR/meta3921.XXXXXX");trap 'rm -rf "$w"' EXIT
cp /tmp/zs-base235/zeros3.go "$w/zeros3.go";(cd "$w";patch --fuzz=0 -p1 </tmp/zs-resume/studies/3879/out/candidate.patch;patch --fuzz=0 -p1 </tmp/zs-resume/studies/3897/out/candidate.patch)
blob=6cb42ba9af5475a364069c0703bad8e06034c517;test "$(git hash-object "$w/zeros3.go")" = "$blob"
PYTHONPATH="$base/zs-array2093-vendor" python studies/3837/producer.py studies/3731/out/producer.json >"$w/3837.json";cmp studies/3837/out/producer.json "$w/3837.json"
python studies/3921/materialize.py "$w/zeros3.go";test "$(git hash-object studies/3921/native.patch)" = 872bbafac383f01accd773c7675cf9718f176fa1
cmp studies/3921/stock_oracle_test.go studies/3897/regression_test.go
bash recovery-support/qualify-independent-large-holdout-granular-resume-20261229.sh "$w/zeros3.go" "$blob" studies/3921 '^TestBacklogNative(MetadataProof3921|StreamingProofBatches3897)$' producer_guard235_test.go owner_helpers1467_test.go studies/3921/out
