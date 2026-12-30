#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume
base=/workspace/scratch/59970b1bf780
export PATH="$base/zs-dot.xdz0Ui/toolchain/go/bin:$PATH" GOCACHE=/tmp/zs-resume/cache TMPDIR="$base/zs-native-stage-tmp" ZS4215_INPUT="$base/zs-las4215" ZS4219_INPUT="$base/zs-copc4219"
exec 9>/tmp/native-stage-0329.lock;flock 9
test ! -f studies/4220/out/qualification.exit || exit 0
test "$(cat studies/4217/out/qualification.exit)" = 0
test "$(cat studies/4220/out/preflight.exit)" = 0
test "$(cat studies/4218/out/qualification.exit)" = 0
test "$(cat studies/4219/out/qualification.exit)" = 0
w=$(mktemp -d "$TMPDIR/copc4220.XXXXXX");trap 'rm -rf "$w"' EXIT
python studies/4215/acquire.py "$ZS4215_INPUT" > "$w/source.sha256";cmp studies/4215/out/source.sha256 "$w/source.sha256"
bash studies/4219/acquire.sh "$ZS4219_INPUT" > "$w/autzen.sha256";cmp studies/4219/out/source.sha256 "$w/autzen.sha256"
cp /tmp/zs-base235/zeros3.go "$w/zeros3.go";(cd "$w";patch --fuzz=0 -p1 < /tmp/zs-resume/studies/4217/out/candidate.patch)
blob=$(cat studies/4217/out/final-engine.txt);test "$(git hash-object "$w/zeros3.go")" = "$blob"
python studies/4220/materialize.py "$w/zeros3.go"
bash recovery-support/qualify-independent-large-holdout-granular-resume-20261229.sh "$w/zeros3.go" "$blob" studies/4220 '^TestBacklogNativeCOPCPhysical4220$' producer_guard235_test.go owner_helpers1467_test.go studies/4220/out
