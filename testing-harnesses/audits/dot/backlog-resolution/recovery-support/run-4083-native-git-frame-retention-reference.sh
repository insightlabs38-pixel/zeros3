#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume
base=/workspace/scratch/59970b1bf780
export PATH="$base/zs-dot.xdz0Ui/toolchain/go/bin:$PATH" GOCACHE=/tmp/zs-resume/cache TMPDIR="$base/zs-native-stage-tmp" PYTHONDONTWRITEBYTECODE=1
exec 9>/tmp/native-stage-0329.lock;flock 9
test ! -f studies/4083/out/qualification.exit || exit 0
test "$(cat studies/4082/out/reference.exit)" = 0
w=$(mktemp -d "$TMPDIR/git4083.XXXXXX");trap 'rm -rf "$w"' EXIT
python studies/4082/producer.py "$w/input" >"$w/manifest.json";cmp studies/4083/out/manifest.json "$w/manifest.json"
python studies/4083/extract.py /tmp/zs-base235/zeros3.go "$w/oracle.go";gofmt -w "$w/oracle.go";cmp studies/4083/stock_oracle_test.go "$w/oracle.go"
export ZS4083_PACK="$w/input/fixture.pack"
bash recovery-support/qualify-reference.single-20261226T1617.sh /tmp/zs-base235/zeros3.go 1baf52aba7b0f17a40d9b176629462465becff13 studies/4083 '^TestBacklogNativeGitFrameRetention4083$' owner_helpers1467_test.go studies/4083/out
