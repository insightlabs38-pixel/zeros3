#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume;base=/workspace/scratch/59970b1bf780
export PATH="$base/zs-dot.xdz0Ui/toolchain/go/bin:$PATH" GOCACHE=/tmp/zs-resume/cache TMPDIR="$base/zs-native-stage-tmp" GOTOOLCHAIN=local GOPROXY=off
exec 9>/tmp/native-stage-0329.lock;flock 9
test ! -f studies/4683/out/qualification.exit || exit 0
test "$(cat studies/4683/out/preflight.exit)" = 0
w=$(mktemp -d "$TMPDIR/refs4683.XXXXXX");trap 'rm -rf "$w"' EXIT
python studies/4680/acquire.py "$base/zs-refs4680" >"$w/acquire.txt";cmp studies/4680/out/acquire.txt "$w/acquire.txt"
python studies/4681/reference.py >"$w/ref.json";cmp studies/4681/out/result.json "$w/ref.json"
python studies/4682/reference.py >"$w/crc.json";cmp studies/4682/out/result.json "$w/crc.json"
blob=1baf52aba7b0f17a40d9b176629462465becff13;test "$(git hash-object /tmp/zs-base235/zeros3.go)" = "$blob"
python studies/4683/materialize.py /tmp/zs-base235/zeros3.go
bash recovery-support/qualify-independent-large-holdout-granular-resume-20261229.sh /tmp/zs-base235/zeros3.go "$blob" studies/4683 '^TestReFSBlockUnitReceipts4683$' producer_guard235_test.go owner_helpers1467_test.go studies/4683/out
