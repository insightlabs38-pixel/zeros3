#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume
base=/workspace/scratch/59970b1bf780
export PATH="$base/zs-dot.xdz0Ui/toolchain/go/bin:$PATH" GOCACHE=/tmp/zs-resume/cache TMPDIR="$base/zs-native-stage-tmp"
exec 9>/tmp/native-stage-0329.lock;flock 9
if test -f studies/3817/out/qualification.exit;then exit 0;fi
for n in 3721 3775;do test -f studies/$n/out/qualification.exit && test "$(cat studies/$n/out/qualification.exit)" = 0 || exit 0;done
w=$(mktemp -d "$TMPDIR/nix-concat3817.XXXXXX");trap 'rm -rf "$w"' EXIT
bash recovery-support/compose-3721-exact-xz.sh "$w"
(cd "$w/transport";patch --fuzz=0 -p1 </tmp/zs-resume/studies/3721/out/candidate.patch)
test "$(git hash-object "$w/transport/zeros3.go")" = "$(cat studies/3721/out/final-engine.txt)"
cp "$w/xz/zeros3.go" "$w/old.go"
mkdir "$w/final";cp "$w/old.go" "$w/final/zeros3.go"
(cd "$w/final";patch --fuzz=0 -p1 </tmp/zs-resume/studies/3775/out/candidate.patch)
test "$(git hash-object "$w/final/zeros3.go")" = "$(cat studies/3775/out/final-engine.txt)"
(cd "$w/xz";patch --fuzz=0 -p1 </tmp/zs-resume/studies/3775/native.patch)
test "$(git hash-object "$w/xz/zeros3.go")" = "$(cat studies/3775/out/preflight-engine.txt)"
python studies/3817/compose.py "$w"
blob=$(git hash-object "$w/transport/zeros3.go");test "$blob" = 062b4e21c33abc52edad454ad1ccf3161da78a71
bash recovery-support/restore-queued-xz-reference-fixtures.sh nar
python studies/3817/producer.py "$base" >"$w/3817.json";cmp studies/3817/out/producers.json "$w/3817.json"
bash recovery-support/qualify-reference.single-20261226T1617.sh "$w/transport/zeros3.go" "$blob" studies/3817 '^TestBacklogNativeNixConcatenatedTransport3817$' owner_helpers1467_test.go studies/3817/out
