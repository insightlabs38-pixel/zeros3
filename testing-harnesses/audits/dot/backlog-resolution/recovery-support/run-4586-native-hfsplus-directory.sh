#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume;base=/workspace/scratch/59970b1bf780
export PATH="$base/zs-dot.xdz0Ui/toolchain/go/bin:$PATH" GOCACHE=/tmp/zs-resume/cache TMPDIR="$base/zs-native-stage-tmp" GOTOOLCHAIN=local GOPROXY=off
exec 9>/tmp/native-stage-0329.lock;flock 9
test ! -f studies/4586/out/qualification.exit || exit 0
test "$(cat studies/4586/out/preflight.exit)" = 0
w=$(mktemp -d "$TMPDIR/hfs4586.XXXXXX");trap 'rm -rf "$w"' EXIT
export ZS4583_INPUT="$base/zs-hfs4583" PYTHONPATH="$base/zs-hfs4583/vendor"
python studies/4583/acquire.py "$ZS4583_INPUT" >"$w/acquire.txt";cmp studies/4583/out/acquire.txt "$w/acquire.txt"
python studies/4584/reference.py "$ZS4583_INPUT" >"$w/external.json";cmp studies/4584/out/result.json "$w/external.json"
python studies/4585/reference.py "$ZS4583_INPUT" >"$w/independent.json";cmp studies/4585/out/result.json "$w/independent.json"
blob=1baf52aba7b0f17a40d9b176629462465becff13;test "$(git hash-object /tmp/zs-base235/zeros3.go)" = "$blob"
python studies/4586/materialize.py /tmp/zs-base235/zeros3.go
bash recovery-support/qualify-independent-large-holdout-granular-resume-20261229.sh /tmp/zs-base235/zeros3.go "$blob" studies/4586 '^TestHFSPlusDirectory4586$' producer_guard235_test.go owner_helpers1467_test.go studies/4586/out
