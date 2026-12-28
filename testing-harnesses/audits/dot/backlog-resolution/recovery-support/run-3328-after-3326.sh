#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume
base=/workspace/scratch/59970b1bf780
export PATH="$base/zs-dot.xdz0Ui/toolchain/go/bin:$PATH" GOCACHE=/tmp/zs-resume/cache TMPDIR="$base/zs-native-stage-tmp"
exec 9>/tmp/native-stage-0329.lock;flock 9
if test -f studies/3328/out/qualification.exit;then exit 0;fi
for i in 3317 3326;do if ! test -f studies/$i/out/qualification.exit || test "$(cat studies/$i/out/qualification.exit)" != 0;then echo "Wait for exact qualified $i";exit 0;fi;done
w=$(mktemp -d /tmp/zs-search3328.XXXXXX);trap 'rm -rf "$w"' EXIT;cp /tmp/zs-base235/zeros3.go "$w/zeros3.go"
for i in 3312 3317 3326;do (cd "$w";patch --fuzz=0 -p1 < /tmp/zs-resume/studies/$i/out/candidate.patch);test "$(git hash-object "$w/zeros3.go")" = "$(cat studies/$i/out/final-engine.txt)";done
blob=$(cat studies/3326/out/final-engine.txt)
bash recovery-support/restore-fashion3319.sh
for n in v1 v2;do p=studies/3316/finite_vector_$n.parquet;if ! test -f "$p";then base64 -d "$p.b64" > "$p";fi;done
python studies/3328/materialize.py "$w/zeros3.go"
bash recovery-support/qualify-independent-large-holdout-20261228.sh "$w/zeros3.go" "$blob" studies/3328 '^TestBacklogNative(FiniteVector3326|VectorSearch3328)$' producer_guard235_test.go owner_helpers1467_test.go studies/3328/out
