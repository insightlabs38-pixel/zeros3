#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume;base=/workspace/scratch/59970b1bf780
export PATH="$base/zs-dot.xdz0Ui/toolchain/go/bin:$PATH" GOCACHE=/tmp/zs-resume/cache TMPDIR="$base/zs-native-stage-tmp" GOTOOLCHAIN=local GOPROXY=off
exec 9>/tmp/native-stage-0329.lock;flock 9
test ! -f studies/4691/out/qualification.exit || exit 0
test "$(cat studies/4691/out/preflight.exit)" = 0
w=$(mktemp -d "$TMPDIR/lmdb4691.XXXXXX");trap 'rm -rf "$w"' EXIT
export ZS4689_BASE="$w/input"
python studies/4689/restore.py "$ZS4689_BASE" >"$w/restore.txt";cmp studies/4689/out/restore.txt "$w/restore.txt"
python studies/4690/reference.py "$ZS4689_BASE" >"$w/reference.json";cmp studies/4690/out/result.json "$w/reference.json"
blob=1baf52aba7b0f17a40d9b176629462465becff13;test "$(git hash-object /tmp/zs-base235/zeros3.go)" = "$blob"
python studies/4691/materialize.py /tmp/zs-base235/zeros3.go
bash recovery-support/qualify-independent-large-holdout-granular-resume-20261229.sh /tmp/zs-base235/zeros3.go "$blob" studies/4691 '^TestLMDB09Directory4691$' producer_guard235_test.go owner_helpers1467_test.go studies/4691/out
