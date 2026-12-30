#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume;base=/workspace/scratch/59970b1bf780
export PATH="$base/zs-dot.xdz0Ui/toolchain/go/bin:$PATH" GOCACHE=/tmp/zs-resume/cache TMPDIR="$base/zs-native-stage-tmp" GOTOOLCHAIN=local GOPROXY=off
exec 9>/tmp/native-stage-0329.lock;flock 9
test ! -f studies/4595/out/qualification.exit || exit 0
test "$(cat studies/4595/out/preflight.exit)" = 0
w=$(mktemp -d "$TMPDIR/sparse4595.XXXXXX");trap 'rm -rf "$w"' EXIT
export ZS4583_INPUT="$base/zs-hfs4583" ZS4594_INPUT="$w/controls" PYTHONPATH="$base/zs-modi4587/vendor"
python studies/4583/acquire.py "$ZS4583_INPUT" >"$w/acquire1.txt";cmp studies/4583/out/acquire.txt "$w/acquire1.txt"
python studies/4587/acquire.py "$base/zs-modi4587" >"$w/acquire2.txt";cmp studies/4587/out/acquire.txt "$w/acquire2.txt"
python studies/4594/producer.py "$ZS4583_INPUT" "$ZS4594_INPUT" >"$w/controls.json";cmp studies/4594/out/result.json "$w/controls.json"
blob=1baf52aba7b0f17a40d9b176629462465becff13;test "$(git hash-object /tmp/zs-base235/zeros3.go)" = "$blob"
python studies/4595/materialize.py /tmp/zs-base235/zeros3.go
bash recovery-support/qualify-independent-large-holdout-granular-resume-20261229.sh /tmp/zs-base235/zeros3.go "$blob" studies/4595 '^TestAppleSparseDirectory4595$' producer_guard235_test.go owner_helpers1467_test.go studies/4595/out
