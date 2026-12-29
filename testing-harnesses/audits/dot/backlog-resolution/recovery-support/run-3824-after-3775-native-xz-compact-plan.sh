#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume
base=/workspace/scratch/59970b1bf780
export PATH="$base/zs-dot.xdz0Ui/toolchain/go/bin:$PATH" GOCACHE=/tmp/zs-resume/cache TMPDIR="$base/zs-native-stage-tmp"
exec 9>/tmp/native-stage-0329.lock;flock 9
if test -f studies/3824/out/qualification.exit;then exit 0;fi
test "$(cat studies/3775/out/qualification.exit)" = 0
w=$(mktemp -d "$TMPDIR/xz3824.XXXXXX");trap 'rm -rf "$w"' EXIT
cp /tmp/zs-base235/zeros3.go "$w/zeros3.go"
(cd "$w";patch --fuzz=0 -p1 </tmp/zs-resume/studies/3696/out/candidate.patch;patch --fuzz=0 -p1 </tmp/zs-resume/studies/3775/out/candidate.patch)
blob=$(cat studies/3775/out/final-engine.txt);test "$blob" = 33c335d416e5f631bf6a984cac8b1588d243819c;test "$(git hash-object "$w/zeros3.go")" = "$blob"
bash recovery-support/restore-queued-xz-reference-fixtures.sh concat
python studies/3775/producer.py "$base" >"$w/3775.json";cmp studies/3775/out/producers.json "$w/3775.json"
python studies/3818/producer.py "$base" >"$w/3818.json";cmp studies/3818/out/producers.json "$w/3818.json"
python studies/3824/producer.py "$base" >"$w/3824.json";cmp studies/3824/out/producers.json "$w/3824.json"
python studies/3824/materialize.py "$w/zeros3.go"
bash recovery-support/qualify-independent-large-holdout-granular-resume-20261229.sh "$w/zeros3.go" "$blob" studies/3824 '^TestBacklogNative(ConcatXZ3775|XZCompactPlan3824|CheckedXZStream3597)$' producer_guard235_test.go owner_helpers1467_test.go studies/3824/out
