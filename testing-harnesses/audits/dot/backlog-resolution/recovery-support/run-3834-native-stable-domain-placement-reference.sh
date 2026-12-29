#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume
base=/workspace/scratch/59970b1bf780
export PATH="$base/zs-dot.xdz0Ui/toolchain/go/bin:$PATH" GOCACHE=/tmp/zs-resume/cache TMPDIR="$base/zs-native-stage-tmp"
exec 9>/tmp/native-stage-0329.lock;flock 9
if test -f studies/3834/out/qualification.exit;then exit 0;fi
blob=1baf52aba7b0f17a40d9b176629462465becff13;test "$(git hash-object /tmp/zs-base235/zeros3.go)" = "$blob"
w=$(mktemp -d "$TMPDIR/stable3834.XXXXXX");trap 'rm -rf "$w"' EXIT
bash recovery-support/restore-actual-3780-training-and-3747-wal.sh 3780
bash recovery-support/restore-actual-3780-training-and-3747-wal.sh 3747
if ! test -f "$base/zs-chain3789-a/cut15.sqlite";then python studies/3789/producer.py "$base/zs-wal3747/base" "$base/zs-chain3789-a" >"$w/3789.json";cmp studies/3789/out/producer.json "$w/3789.json";fi
if ! test -f "$base/zs-pq-wide-mixed3731/cols128-rg16-dict.parquet";then PYTHONPATH="$base/zs-array2093-vendor" python studies/3731/producer.py "$base" >"$w/3731.json";cmp studies/3731/out/producer.json "$w/3731.json";fi
bash recovery-support/qualify-reference.single-20261226T1617.sh /tmp/zs-base235/zeros3.go "$blob" studies/3834 '^TestBacklogNativeStableDomainPlacement3834$' owner_helpers1467_test.go studies/3834/out
