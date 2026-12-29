#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume
base=/workspace/scratch/59970b1bf780
export PATH="$base/zs-dot.xdz0Ui/toolchain/go/bin:$PATH" GOCACHE=/tmp/zs-resume/cache TMPDIR="$base/zs-native-stage-tmp"
exec 9>/tmp/native-stage-0329.lock;flock 9
if test -f studies/3814/out/qualification.exit;then exit 0;fi
test "$(cat studies/3771/out/qualification.exit)" = 0
w=$(mktemp -d "$TMPDIR/xz3814.XXXXXX");trap 'rm -rf "$w"' EXIT
cp /tmp/zs-base235/zeros3.go "$w/zeros3.go"
(cd "$w";patch --fuzz=0 -p1 </tmp/zs-resume/studies/3696/out/candidate.patch;patch --fuzz=0 -p1 </tmp/zs-resume/studies/3771/out/candidate.patch)
blob=$(cat studies/3771/out/final-engine.txt);test "$blob" = 054b1a40714624e6703600d046ad9dab866375ec;test "$(git hash-object "$w/zeros3.go")" = "$blob"
d="$base/zs-bcj-cross3618"
if ! test -f "$d/native3620/arm64-whole.filtered" || ! test -f "$d/native3627/riscv64-whole.xz";then
 if ! test -f "$d/gofmt-arm64-a" || ! test -f "$d/gofmt-riscv64-b";then bash studies/3618/producer.sh;fi
 python studies/3618/reference.py "$base" >"$w/3618.json";cmp studies/3618/out/result.json "$w/3618.json"
 python studies/3619/reference.py "$base" >"$w/3619.json";cmp studies/3619/out/result.json "$w/3619.json"
 python studies/3620/producer.py "$base" >"$w/3620.json";cmp studies/3620/out/result.json "$w/3620.json"
 python studies/3627/producer.py "$base" >"$w/3627.json";cmp studies/3627/out/producers.json "$w/3627.json"
fi
bash recovery-support/restore-queued-xz-reference-fixtures.sh chain
python studies/3814/producer.py "$base" >"$w/3814.json";cmp studies/3814/out/producers.json "$w/3814.json"
python studies/3814/materialize.py "$w/zeros3.go"
bash recovery-support/qualify-independent-large-holdout-granular-resume-20261229.sh "$w/zeros3.go" "$blob" studies/3814 '^TestBacklogNative(StreamingArchLeads3814|ArchStage3814|StreamingXZLeads3771)$' producer_guard235_test.go owner_helpers1467_test.go studies/3814/out
