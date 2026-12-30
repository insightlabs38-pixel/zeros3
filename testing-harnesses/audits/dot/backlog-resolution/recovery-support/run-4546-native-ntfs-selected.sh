#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume;base=/workspace/scratch/59970b1bf780
export PATH="$base/zs-dot.xdz0Ui/toolchain/go/bin:$PATH" GOCACHE=/tmp/zs-resume/cache TMPDIR="$base/zs-native-stage-tmp" GOTOOLCHAIN=local GOPROXY=off
exec 9>/tmp/native-stage-0329.lock;flock 9
test ! -f studies/4546/out/qualification.exit || exit 0
test "$(cat studies/4546/out/preflight.exit)" = 0
w=$(mktemp -d "$TMPDIR/ntfs4546.XXXXXX");trap 'rm -rf "$w"' EXIT
python studies/4539/acquire.py "$base/zs-fs4539" >"$w/acquire.txt";cmp studies/4539/out/acquire.txt "$w/acquire.txt"
python studies/4546/restore.py "$w" "$base/zs-fs4539" >"$w/restore.txt";cmp studies/4546/out/restore.txt "$w/restore.txt"
export ZS4540_INPUT="$w/4540" ZS4542_INPUT="$w/4542" ZS4544_INPUT="$w/4544"
python studies/4541/reference.py "$ZS4540_INPUT" >"$w/4541.json";cmp studies/4541/out/result.json "$w/4541.json"
python studies/4543/reference.py "$ZS4542_INPUT" >"$w/4543.json";cmp studies/4543/out/result.json "$w/4543.json"
python studies/4545/reference.py "$ZS4544_INPUT" >"$w/4545.json";cmp studies/4545/out/result.json "$w/4545.json"
bash recovery-support/qualify-independent-large-holdout-granular-resume-20261229.sh /tmp/zs-base235/zeros3.go 1baf52aba7b0f17a40d9b176629462465becff13 studies/4546 '^TestNTFSSelected4546$' producer_guard235_test.go owner_helpers1467_test.go studies/4546/out
