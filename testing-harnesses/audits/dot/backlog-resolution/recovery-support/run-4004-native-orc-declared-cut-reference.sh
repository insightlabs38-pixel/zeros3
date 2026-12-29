#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume
base=/workspace/scratch/59970b1bf780
export PATH="$base/zs-dot.xdz0Ui/toolchain/go/bin:$PATH" GOCACHE=/tmp/zs-resume/cache TMPDIR="$base/zs-native-stage-tmp" PYTHONPATH="$base/zs-array2093-vendor:$base/zs-datafusion3943-vendor"
exec 9>/tmp/native-stage-0329.lock;flock 9
test ! -f studies/4004/out/qualification.exit || exit 0
test "$(cat studies/4003/out/compare.exit)" = 0
w=$(mktemp -d "$TMPDIR/orc4004.XXXXXX");trap 'rm -rf "$w"' EXIT
mkdir "$w/input"
python studies/4003/producer.py "$w/input" >"$w/producer.json"
python - "$w/producer.json" <<'PY'
import json,sys
a=json.load(open(sys.argv[1]));b=json.load(open("studies/4003/out/result.json"))["producer"];assert a==b
PY
export ZS4004_INPUT="$w/input"
bash recovery-support/qualify-reference.single-20261226T1617.sh /tmp/zs-base235/zeros3.go 1baf52aba7b0f17a40d9b176629462465becff13 studies/4004 '^TestBacklogNativeORCDeclaredCuts4004$' owner_helpers1467_test.go studies/4004/out
