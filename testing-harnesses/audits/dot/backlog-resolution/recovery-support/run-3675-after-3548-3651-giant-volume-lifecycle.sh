#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume
base=/workspace/scratch/59970b1bf780
export PATH="$base/zs-dot.xdz0Ui/toolchain/go/bin:$PATH" GOCACHE=/tmp/zs-resume/cache TMPDIR="$base/zs-native-stage-tmp"
exec 9>/tmp/native-stage-0329.lock;flock 9
if test -f studies/3675/out/qualification.exit;then exit 0;fi
w=$(mktemp -d "$TMPDIR/fill3675.XXXXXX");trap 'rm -rf "$w"' EXIT
cp /tmp/zs-base235/zeros3.go "$w/zeros3.go"
for n in 3540 3548;do test "$(cat studies/$n/out/qualification.exit)" = 0;(cd "$w";patch --fuzz=0 -p1 </tmp/zs-resume/studies/$n/out/candidate.patch);test "$(git hash-object "$w/zeros3.go")" = "$(cat studies/$n/out/final-engine.txt)";done
test "$(cat studies/3651/out/qualification.exit)" = 0
test "$(cat studies/3651/out/final-engine.txt)" = 5969c9b4d918d1fa6a17a94a6f09d2e00c76202f
(cd "$w";patch --fuzz=0 -p1 </tmp/zs-resume/studies/3651/native.patch)
blob=$(git hash-object "$w/zeros3.go");test "$blob" = 5e3644b2bbe8be08c06d6ba1797ea6a595a4fbfd;printf '%s\n' "$blob" >studies/3675/out/combined-reference-blob.txt
if ! test -x "$base/zs-android-sparse3535/root/usr/bin/img2simg";then bash recovery-support/restore-android-sparse3535.sh;fi
python studies/3654/producer.py "$base" >"$w/producer.json";cmp studies/3654/out/producer.json "$w/producer.json"
bash recovery-support/qualify-reference.single-20261226T1617.sh "$w/zeros3.go" "$blob" studies/3675 '^TestBacklogNativeMixedSparseLifecycle3675$' owner_helpers1467_test.go studies/3675/out
