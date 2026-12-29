#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume
base=/workspace/scratch/59970b1bf780
export PATH="$base/zs-dot.xdz0Ui/toolchain/go/bin:$PATH" GOCACHE=/tmp/zs-resume/cache TMPDIR="$base/zs-native-stage-tmp"
exec 9>/tmp/native-stage-0329.lock;flock 9
test ! -f studies/3542/out/qualification.exit || exit 0
for n in 3451 3539 3532;do test "$(cat studies/$n/out/qualification.exit)" = 0;done
bash recovery-support/restore-sif3530.sh
tmp=$(mktemp -d "$TMPDIR/nested-sif.XXXXXX");trap 'rm -rf -- "$tmp"' EXIT
owner=/tmp/zs-base235/zeros3.go
test "$(git hash-object "$owner")" = 1baf52aba7b0f17a40d9b176629462465becff13
for spec in 3451:erofs.go.txt 3539:squash.go.txt 3532:sif.go.txt;do
 n=${spec%%:*};f=${spec#*:}
 cp "$owner" "$tmp/zeros3.go"
 (cd "$tmp";patch --fuzz=0 -p1 </tmp/zs-resume/studies/$n/out/candidate.patch)> /dev/null
 test "$(git hash-object "$tmp/zeros3.go")" = "$(cat studies/$n/out/final-engine.txt)"
 { if test "$n" = 3539;then sed '/"compress\/gzip"/a\ "compress/zlib"' "$owner";else cat "$owner";fi;printf '\n';cat "studies/$n/$f"; }|gofmt >"$tmp/pre.go"
 test "$(git hash-object "$tmp/pre.go")" = "$(cat studies/$n/out/pre-engine.txt)"
done
{ sed '/"compress\/gzip"/a\ "compress/zlib"' "$owner";for f in studies/3451/erofs.go.txt studies/3539/squash.go.txt studies/3532/sif.go.txt;do printf '\n';cat "$f";done; }|gofmt >"$tmp/zeros3.go"
git hash-object "$tmp/zeros3.go" >studies/3542/out/reference-engine.txt
bash recovery-support/qualify-reference.single-20261226T1617.sh "$tmp/zeros3.go" "$(cat studies/3542/out/reference-engine.txt)" studies/3542 '^TestBacklogNativeSIFNested3542$' owner_helpers1467_test.go studies/3542/out
