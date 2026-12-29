#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume
base=/workspace/scratch/59970b1bf780
export PATH="$base/zs-dot.xdz0Ui/toolchain/go/bin:$PATH" GOCACHE=/tmp/zs-resume/cache TMPDIR="$base/zs-native-stage-tmp" PYTHONPATH="$base/zs-datafusion3943-vendor:$base/zs-array2093-vendor"
exec 9>/tmp/native-stage-0329.lock;flock 9
test ! -f studies/3953/out/qualification.exit || exit 0
test "$(cat studies/3948/out/qualification.exit)" = 0
w=$(mktemp -d "$TMPDIR/alp3953.XXXXXX");trap 'rm -rf "$w"' EXIT
cp /tmp/zs-base235/zeros3.go "$w/zeros3.go";(cd "$w";patch --fuzz=0 -p1 </tmp/zs-resume/studies/3163/out/candidate.patch)
blob=04b8e6274dd69d4e1e85623fc097f527bd67c34c;test "$(git hash-object "$w/zeros3.go")" = "$blob"
python studies/3953/materialize.py "$w/zeros3.go";test "$(git hash-object studies/3953/native.patch)" = 961f3dcae06bfd6e5c4cfc426f20deb5dfa81e6a
mkdir "$w/inputs";python studies/3947/replay_canonical.py "$w/inputs" >"$w/producer.json";cmp studies/3947/out/result.json "$w/producer.json"
python studies/3952/experiment.py "$w/inputs" >"$w/scopes.json";cmp studies/3952/out/result.json "$w/scopes.json"
export ZS3953_INPUT="$w/inputs"
bash recovery-support/qualify-independent-large-holdout-granular-resume-20261229.sh "$w/zeros3.go" "$blob" studies/3953 '^TestBacklogNativeCompressedALP3953$' producer_guard235_test.go owner_helpers1467_test.go studies/3953/out
