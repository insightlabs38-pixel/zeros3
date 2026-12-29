#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume
base=/workspace/scratch/59970b1bf780
export PATH="$base/zs-dot.xdz0Ui/toolchain/go/bin:$PATH" GOCACHE=/tmp/zs-resume/cache TMPDIR="$base/zs-native-stage-tmp"
exec 9>/tmp/native-stage-0329.lock;flock 9
if test -f studies/3777/out/qualification.exit;then exit 0;fi
for n in 3696 3771;do test -f studies/$n/out/qualification.exit && test "$(cat studies/$n/out/qualification.exit)" = 0 || exit 0;done
w=$(mktemp -d "$TMPDIR/xz3777.XXXXXX");trap 'rm -rf "$w"' EXIT
cp /tmp/zs-base235/zeros3.go "$w/zeros3.go"
for n in 3696 3771;do (cd "$w";patch --fuzz=0 -p1 </tmp/zs-resume/studies/$n/out/candidate.patch);test "$(git hash-object "$w/zeros3.go")" = "$(cat studies/$n/out/final-engine.txt)";done
blob=$(cat studies/3771/out/final-engine.txt)
bash recovery-support/restore-queued-xz-reference-fixtures.sh x86
python studies/3777/producer.py "$base" >"$w/producer.json";cmp studies/3777/out/producers.json "$w/producer.json"
python studies/3777/materialize.py "$w/zeros3.go"
bash recovery-support/qualify-independent-large-holdout-granular-resume-20261229.sh "$w/zeros3.go" "$blob" studies/3777 '^TestBacklogNativeStreaming(X86Leads3777|XZLeads3771)$' producer_guard235_test.go owner_helpers1467_test.go studies/3777/out
