#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume
base=/workspace/scratch/59970b1bf780
export PATH="$base/zs-dot.xdz0Ui/toolchain/go/bin:$PATH" GOCACHE=/tmp/zs-resume/cache TMPDIR="$base/zs-native-stage-tmp"
exec 9>/tmp/native-stage-0329.lock;flock 9
if test -f studies/3771/out/qualification.exit;then exit 0;fi
test "$(cat studies/3696/out/qualification.exit)" = 0
w=$(mktemp -d "$TMPDIR/xz3771.XXXXXX");trap 'rm -rf "$w"' EXIT
cp /tmp/zs-base235/zeros3.go "$w/zeros3.go";(cd "$w";patch --fuzz=0 -p1 </tmp/zs-resume/studies/3696/out/candidate.patch)
blob=$(cat studies/3696/out/final-engine.txt);test "$blob" = ce85b04c98b78b6c5659f448c4ab9d638d8ed412;test "$(git hash-object "$w/zeros3.go")" = "$blob"
bash recovery-support/restore-queued-xz-reference-fixtures.sh chain
python studies/3771/producer.py "$base" >"$w/producer.json";cmp studies/3771/out/producers.json "$w/producer.json"
python studies/3771/materialize.py "$w/zeros3.go"
bash recovery-support/qualify-independent-large-holdout-granular-resume-20261229.sh "$w/zeros3.go" "$blob" studies/3771 '^TestBacklogNativeStreamingXZLeads3771$' producer_guard235_test.go owner_helpers1467_test.go studies/3771/out
