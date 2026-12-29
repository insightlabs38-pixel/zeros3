#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume
base=/workspace/scratch/59970b1bf780
export PATH="$base/zs-dot.xdz0Ui/toolchain/go/bin:$PATH" GOCACHE=/tmp/zs-resume/cache TMPDIR="$base/zs-native-stage-tmp"
exec 9>/tmp/native-stage-0329.lock;flock 9
if test -f studies/3646/out/qualification.exit;then exit 0;fi
test "$(cat studies/3636/out/qualification.exit)" = 0
w=$(mktemp -d "$TMPDIR/lr51-3646.XXXXXX");trap 'rm -rf "$w"' EXIT
cp /tmp/zs-base235/zeros3.go "$w/zeros3.go";(cd "$w";patch --fuzz=0 -p1 </tmp/zs-resume/studies/3636/out/candidate.patch)
blob=$(cat studies/3636/out/final-engine.txt);test "$(git hash-object "$w/zeros3.go")" = "$blob"
d="$base/zs-lr51-3635";mkdir -p "$d";python studies/3635/reproduce_corpus.py studies/3635/selected.tsv "$d" >studies/3646/out/producer.txt;cmp studies/3635/selected.tsv "$d/manifest.tsv"
bash recovery-support/qualify-reference.single-20261226T1617.sh "$w/zeros3.go" "$blob" studies/3646 '^TestBacklogNativeLR51Physical3646$' owner_helpers1467_test.go studies/3646/out
