#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume
base=/workspace/scratch/59970b1bf780
export PATH="$base/zs-dot.xdz0Ui/toolchain/go/bin:$PATH" GOCACHE=/tmp/zs-resume/cache TMPDIR="$base/zs-native-stage-tmp"
exec 9>/tmp/native-stage-0329.lock;flock 9
if test -f studies/3642/out/qualification.exit;then exit 0;fi
w=$(mktemp -d "$TMPDIR/compact-desc3642.XXXXXX");trap 'rm -rf "$w"' EXIT
for n in 3632 3634;do
 test "$(cat studies/$n/out/qualification.exit)" = 0
 mkdir "$w/$n";cp /tmp/zs-base235/zeros3.go "$w/$n/zeros3.go"
 (cd "$w/$n";patch --fuzz=0 -p1 </tmp/zs-resume/studies/$n/out/candidate.patch)
 test "$(git hash-object "$w/$n/zeros3.go")" = "$(cat studies/$n/out/final-engine.txt)"
done
cp /tmp/zs-base235/zeros3.go "$w/zeros3.go"
python studies/3642/compose.py "$w/zeros3.go"
blob=4a44ef26925379e38b4b31c7e6674a826a3b31d2
test "$(git hash-object "$w/zeros3.go")" = "$blob"
if ! test -f "$base/zs-bcj-cross3618/gofmt-arm64-a";then bash studies/3618/producer.sh;fi
python studies/3642/materialize.py "$w/zeros3.go"
bash recovery-support/qualify-independent-large-holdout-granular-resume-20261229.sh "$w/zeros3.go" "$blob" studies/3642 '^TestBacklog(CompiledDescriptor|NativeCompiledDetached)3642$' producer_guard235_test.go owner_helpers1467_test.go studies/3642/out
