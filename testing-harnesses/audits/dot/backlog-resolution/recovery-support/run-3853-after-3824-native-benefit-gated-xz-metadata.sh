#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume
base=/workspace/scratch/59970b1bf780
export PATH="$base/zs-dot.xdz0Ui/toolchain/go/bin:$PATH" GOCACHE=/tmp/zs-resume/cache TMPDIR="$base/zs-native-stage-tmp"
exec 9>/tmp/native-stage-0329.lock;flock 9
if test -f studies/3853/out/qualification.exit;then exit 0;fi
test "$(cat studies/3824/out/qualification.exit)" = 0
test "$(cat studies/3852/out/compare.exit)" = 0
w=$(mktemp -d "$TMPDIR/xz3853.XXXXXX");trap 'rm -rf "$w"' EXIT
cp /tmp/zs-base235/zeros3.go "$w/zeros3.go"
(cd "$w";patch --fuzz=0 -p1 </tmp/zs-resume/studies/3696/out/candidate.patch;patch --fuzz=0 -p1 </tmp/zs-resume/studies/3775/out/candidate.patch;patch --fuzz=0 -p1 </tmp/zs-resume/studies/3824/out/candidate.patch)
blob=$(cat studies/3824/out/final-engine.txt);test "$blob" = 4fddddfefd9b3ed86b40e67580dc15196ab32f15;test "$(git hash-object "$w/zeros3.go")" = "$blob"
bash recovery-support/restore-queued-xz-reference-fixtures.sh concat
for id in 3775 3818 3824 3849 3850 3851;do python "studies/$id/producer.py" "$base" >"$w/$id.json";cmp "studies/$id/out/producers.json" "$w/$id.json";done
python studies/3853/materialize.py "$w/zeros3.go"
bash recovery-support/qualify-independent-large-holdout-granular-resume-20261229.sh "$w/zeros3.go" "$blob" studies/3853 '^TestBacklogNative(ConcatXZ3775|XZCompactPlan3824|CheckedXZStream3597|XZAdaptiveMetadata3853)$' producer_guard235_test.go owner_helpers1467_test.go studies/3853/out
