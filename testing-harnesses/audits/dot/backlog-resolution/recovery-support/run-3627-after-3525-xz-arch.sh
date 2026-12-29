#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume
base=/workspace/scratch/59970b1bf780
export PATH="$base/zs-dot.xdz0Ui/toolchain/go/bin:$PATH" GOCACHE=/tmp/zs-resume/cache TMPDIR="$base/zs-native-stage-tmp"
exec 9>/tmp/native-stage-0329.lock;flock 9
if test -f studies/3627/out/qualification.exit;then exit 0;fi
w=$(mktemp -d "$TMPDIR/xz-arch.XXXXXX");trap 'rm -rf "$w"' EXIT
cp /tmp/zs-base235/zeros3.go "$w/zeros3.go"
for n in 3539 3523 3525;do
 test "$(cat studies/$n/out/qualification.exit)" = 0
 (cd "$w";patch --fuzz=0 -p1 </tmp/zs-resume/studies/$n/out/candidate.patch)
 test "$(git hash-object "$w/zeros3.go")" = "$(cat studies/$n/out/final-engine.txt)"
done
d="$base/zs-bcj-cross3618"
if ! test -f "$d/gofmt-arm64-a" || ! test -f "$d/gofmt-riscv64-b";then bash studies/3618/producer.sh;fi
if ! test -f "$d/gofmt-riscv64-whole-riscv64.xz";then python studies/3618/reference.py "$base" > "$w/reproduced3618.json";cmp studies/3618/out/result.json "$w/reproduced3618.json";fi
if ! test -f "$d/stream3619/riscv64-4294963200.xz";then python studies/3619/reference.py "$base" >"$w/reproduced3619.json";cmp studies/3619/out/result.json "$w/reproduced3619.json";fi
python studies/3627/producer.py "$base" >"$w/reproduced3627.json";cmp studies/3627/out/producers.json "$w/reproduced3627.json"
python studies/3627/materialize.py "$w/zeros3.go"
blob=$(cat studies/3525/out/final-engine.txt)
bash recovery-support/qualify-independent-large-holdout-early-checkpoint-20261229.sh "$w/zeros3.go" "$blob" studies/3627 '^TestBacklogNativeXZArch3627$' producer_guard235_test.go owner_helpers1467_test.go studies/3627/out
