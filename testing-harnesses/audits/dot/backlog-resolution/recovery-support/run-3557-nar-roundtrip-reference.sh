#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume
base=/workspace/scratch/59970b1bf780
export PATH="$base/zs-dot.xdz0Ui/toolchain/go/bin:$PATH" GOCACHE=/tmp/zs-resume/cache TMPDIR="$base/zs-native-stage-tmp"
exec 9>/tmp/native-stage-0329.lock;flock 9
if test -f studies/3557/out/qualification.exit;then exit 0;fi
for n in 3546 3547 3549;do test -f studies/$n/out/qualification.exit && test "$(cat studies/$n/out/qualification.exit)" = 0 || exit 0;done
bash recovery-support/restore-nar3543.sh
w=$(mktemp -d "$TMPDIR/nar-roundtrip.XXXXXX");trap 'rm -rf "$w"' EXIT;owner=/tmp/zs-base235/zeros3.go;test "$(git hash-object "$owner")" = 1baf52aba7b0f17a40d9b176629462465becff13
cp "$owner" "$w/zeros3.go";(cd "$w";patch --fuzz=0 -p1 </tmp/zs-resume/studies/3547/out/candidate.patch)>/dev/null;test "$(git hash-object "$w/zeros3.go")" = "$(cat studies/3547/out/final-engine.txt)"
{ cat "$owner";printf '\n';cat studies/3547/writer.go.txt; }|gofmt >"$w/pre.go";test "$(git hash-object "$w/pre.go")" = "$(cat studies/3547/out/pre-engine.txt)"
cp "$owner" "$w/zeros3.go";(cd "$w";for n in 3546 3549;do patch --fuzz=0 -p1 </tmp/zs-resume/studies/$n/out/candidate.patch;done)>/dev/null;test "$(git hash-object "$w/zeros3.go")" = "$(cat studies/3549/out/final-engine.txt)"
{ cat "$w/zeros3.go";printf '\n';cat studies/3547/writer.go.txt; }|gofmt >"$w/reference.go";git hash-object "$w/reference.go" >studies/3557/out/reference-engine.txt
bash recovery-support/qualify-reference.single-20261226T1617.sh "$w/reference.go" "$(cat studies/3557/out/reference-engine.txt)" studies/3557 '^TestBacklogNativeNARRoundtrip3557$' owner_helpers1467_test.go studies/3557/out
