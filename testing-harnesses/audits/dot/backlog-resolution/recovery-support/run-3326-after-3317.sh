#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume
base=/workspace/scratch/59970b1bf780
export PATH="$base/zs-dot.xdz0Ui/toolchain/go/bin:$PATH" GOCACHE=/tmp/zs-resume/cache TMPDIR="$base/zs-native-stage-tmp"
exec 9>/tmp/native-stage-0329.lock;flock 9
if test -f studies/3326/out/qualification.exit;then exit 0;fi
if ! test -f studies/3317/out/qualification.exit || test "$(cat studies/3317/out/qualification.exit)" != 0;then echo 'Wait for exact qualified 3317 semantic source';exit 0;fi
w=$(mktemp -d /tmp/zs-vector3326.XXXXXX);trap 'rm -rf "$w"' EXIT;cp /tmp/zs-base235/zeros3.go "$w/zeros3.go"
(cd "$w";patch --fuzz=0 -p1 < /tmp/zs-resume/studies/3312/out/candidate.patch);test "$(git hash-object "$w/zeros3.go")" = 62824bb736356e03f0631383ab2d3b884192ee3e
(cd "$w";patch --fuzz=0 -p1 < /tmp/zs-resume/studies/3317/out/candidate.patch);blob=$(cat studies/3317/out/final-engine.txt);test "$(git hash-object "$w/zeros3.go")" = "$blob"
bash recovery-support/restore-fashion3319.sh
for n in v1 v2;do p=studies/3316/finite_vector_$n.parquet;if ! test -f "$p";then base64 -d "$p.b64" > "$p";fi;done
python studies/3326/materialize.py "$w/zeros3.go"
bash recovery-support/qualify-independent-large-holdout-20261228.sh "$w/zeros3.go" "$blob" studies/3326 '^TestBacklogNativeFiniteVector3326$' producer_guard235_test.go owner_helpers1467_test.go studies/3326/out
