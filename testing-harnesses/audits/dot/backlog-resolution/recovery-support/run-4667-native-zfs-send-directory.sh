#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume;base=/workspace/scratch/59970b1bf780
export PATH="$base/zs-dot.xdz0Ui/toolchain/go/bin:$PATH" GOCACHE=/tmp/zs-resume/cache TMPDIR="$base/zs-native-stage-tmp" GOTOOLCHAIN=local GOPROXY=off
exec 9>/tmp/native-stage-0329.lock;flock 9
test ! -f studies/4667/out/qualification.exit || exit 0
test "$(cat studies/4667/out/preflight.exit)" = 0
w=$(mktemp -d "$TMPDIR/zfs4667.XXXXXX");trap 'rm -rf "$w"' EXIT
export ZS4662_INPUT="$w/input"
python studies/4662/acquire.py "$ZS4662_INPUT" >"$w/acquire.txt";cmp studies/4662/out/acquire.txt "$w/acquire.txt"
python studies/4663/acquire.py "$base/zs-zfs4663" >"$w/tools.txt";cmp studies/4663/out/acquire.txt "$w/tools.txt"
python studies/4665/reference.py "$ZS4662_INPUT" "$base/zs-zfs4663" >"$w/expanded.txt";cmp studies/4665/out/result.json "$w/expanded.txt"
python studies/4666/reference.py "$ZS4662_INPUT" >"$w/reference.json";cmp studies/4666/out/result.json "$w/reference.json"
blob=1baf52aba7b0f17a40d9b176629462465becff13;test "$(git hash-object /tmp/zs-base235/zeros3.go)" = "$blob"
python studies/4667/materialize.py /tmp/zs-base235/zeros3.go
bash recovery-support/qualify-independent-large-holdout-granular-resume-20261229.sh /tmp/zs-base235/zeros3.go "$blob" studies/4667 '^TestZFSSendDirectory4667$' producer_guard235_test.go owner_helpers1467_test.go studies/4667/out
