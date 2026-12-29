#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume
base=/workspace/scratch/59970b1bf780
export PATH="$base/zs-dot.xdz0Ui/toolchain/go/bin:$PATH" GOCACHE=/tmp/zs-resume/cache TMPDIR="$base/zs-native-stage-tmp"
exec 9>/tmp/native-stage-0329.lock;flock 9
if test -f studies/3650/out/qualification.exit;then exit 0;fi
w=$(mktemp -d "$TMPDIR/gzip3650.XXXXXX");trap 'rm -rf "$w"' EXIT
python studies/3650/producer.py "$base/zs-pq-gzip3650" >"$w/producers.json";cmp studies/3650/out/producers.json "$w/producers.json"
bash recovery-support/qualify-reference.single-20261226T1617.sh /tmp/zs-base235/zeros3.go 1baf52aba7b0f17a40d9b176629462465becff13 studies/3650 '^TestBacklogNativeGzipPageReference3650$' owner_helpers1467_test.go studies/3650/out
