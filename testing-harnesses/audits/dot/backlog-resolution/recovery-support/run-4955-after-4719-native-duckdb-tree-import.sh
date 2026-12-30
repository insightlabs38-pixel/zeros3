#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume;base=/workspace/scratch/59970b1bf780
export PATH="$base/zs-dot.xdz0Ui/toolchain/go/bin:$PATH" GOCACHE=/tmp/zs-resume/cache TMPDIR="$base/zs-native-stage-tmp" GOTOOLCHAIN=local GOPROXY=off GOMAXPROCS=2
exec 9>/tmp/native-stage-0329.lock;flock 9
test ! -f studies/4955/out/qualification.exit || exit 0
test "$(cat studies/4719/out/qualification.exit)" = 0
test "$(cat studies/4733/out/qualification.exit)" = 0
test "$(cat studies/4960/out/qualification.exit 2>/dev/null)" = 0
# Review actual mixed-layout histories before qualifying the automatic policy.
test "$(cat studies/4960/out/policy-decision.txt 2>/dev/null)" = qualify
test "$(cat studies/4955/out/preflight.exit)" = 0
w=$(mktemp -d "$TMPDIR/duck4955.XXXXXX");trap 'rm -rf "$w"' EXIT
export ZS4717_ROOT="$w/input";python studies/4717/restore.py "$ZS4717_ROOT"
python studies/4718/reference.py "$ZS4717_ROOT" > "$w/dir.json";cmp studies/4718/out/reference.json "$w/dir.json"
python studies/4731/reference.py "$ZS4717_ROOT" > "$w/pairs.json";cmp studies/4731/out/reference.json "$w/pairs.json"
cp /tmp/zs-base235/zeros3.go "$w/zeros3.go";(cd "$w";patch --fuzz=0 -p1 </tmp/zs-resume/studies/4719/out/candidate.patch)
blob=$(cat studies/4719/out/final-engine.txt);test "$(git hash-object "$w/zeros3.go")" = "$blob"
python studies/4955/materialize.py "$w/zeros3.go"
bash recovery-support/qualify-independent-large-holdout-granular-resume-20261229.sh "$w/zeros3.go" "$blob" studies/4955 '^TestDuckDBCheckpoint(Tree4955|Reader4955)$' producer_guard235_test.go owner_helpers1467_test.go studies/4955/out
