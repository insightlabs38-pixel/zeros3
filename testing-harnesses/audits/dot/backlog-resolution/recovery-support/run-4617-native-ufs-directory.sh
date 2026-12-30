#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume;base=/workspace/scratch/59970b1bf780
export PATH="$base/zs-dot.xdz0Ui/toolchain/go/bin:$PATH" GOCACHE=/tmp/zs-resume/cache TMPDIR="$base/zs-native-stage-tmp" GOTOOLCHAIN=local GOPROXY=off
exec 9>/tmp/native-stage-0329.lock;flock 9
test ! -f studies/4617/out/qualification.exit || exit 0
test "$(cat studies/4617/out/preflight.exit)" = 0
w=$(mktemp -d "$TMPDIR/ufs4617.XXXXXX");trap 'rm -rf "$w"' EXIT
export ZS4614_INPUT="$base/zs-ufs4614"
python studies/4614/acquire.py "$ZS4614_INPUT" >"$w/acquire.txt";cmp studies/4614/out/acquire.txt "$w/acquire.txt"
python studies/4615/reference.py "$ZS4614_INPUT" >"$w/external.json";cmp studies/4615/out/result.json "$w/external.json"
python studies/4616/reference.py "$ZS4614_INPUT" >"$w/independent.json";cmp studies/4616/out/result.json "$w/independent.json"
blob=1baf52aba7b0f17a40d9b176629462465becff13;test "$(git hash-object /tmp/zs-base235/zeros3.go)" = "$blob"
python studies/4617/materialize.py /tmp/zs-base235/zeros3.go
bash recovery-support/qualify-independent-large-holdout-granular-resume-20261229.sh /tmp/zs-base235/zeros3.go "$blob" studies/4617 '^TestUFSScopedDirectory4617$' producer_guard235_test.go owner_helpers1467_test.go studies/4617/out
