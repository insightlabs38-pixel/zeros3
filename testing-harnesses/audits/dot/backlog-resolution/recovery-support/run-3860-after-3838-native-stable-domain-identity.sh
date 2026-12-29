#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume
base=/workspace/scratch/59970b1bf780
export PATH="$base/zs-dot.xdz0Ui/toolchain/go/bin:$PATH" GOCACHE=/tmp/zs-resume/cache TMPDIR="$base/zs-native-stage-tmp"
exec 9>/tmp/native-stage-0329.lock;flock 9
if test -f studies/3860/out/qualification.exit;then exit 0;fi
test "$(cat studies/3838/out/qualification.exit)" = 0
test "$(git hash-object /tmp/zs-base235/zeros3.go)" = 1baf52aba7b0f17a40d9b176629462465becff13
bash recovery-support/restore-actual-3780-training-and-3747-wal.sh 3780
bash recovery-support/restore-actual-3780-training-and-3747-wal.sh 3747
w=$(mktemp -d "$TMPDIR/prot-heldout3805.XXXXXX");trap 'rm -rf "$w"' EXIT
if ! test -f "$base/zs-pq-wide-mixed3731/cols128-rg16-dict.parquet";then PYTHONPATH="$base/zs-array2093-vendor" python studies/3731/producer.py "$base" >"$w/pq.json";cmp studies/3731/out/producer.json "$w/pq.json";fi
if ! test -f "$base/zs-chain3789-a/cut15.sqlite";then python studies/3789/producer.py "$base/zs-wal3747/base" "$base/zs-chain3789-a" >"$w/sqlite.json";cmp studies/3789/out/producer.json "$w/sqlite.json";fi
sha256sum -c studies/3805/out/input-pins.txt
cp /tmp/zs-base235/zeros3.go "$w/zeros3.go"
(cd "$w";patch --fuzz=0 -p1 </tmp/zs-resume/studies/3838/out/candidate.patch)
blob=$(cat studies/3838/out/final-engine.txt);test "$blob" = af564661e8543b3a47a4973572f6abf52bcc7f6f;test "$(git hash-object "$w/zeros3.go")" = "$blob"
python studies/3860/materialize.py "$w/zeros3.go"
test "$(git hash-object studies/3860/native.patch)" = faf9ca7a72cb9cebe519a0af17508d9c8e6f7ea8
bash recovery-support/qualify-independent-large-holdout-granular-resume-20261229.sh "$w/zeros3.go" "$blob" studies/3860 '^TestBacklog(ProtectionPlacementPartial3803|ProtectionPlacementHeldout3805|ProtectionStableSkew3860|NativeVerifiedDomainPermutation3860)$' producer_guard235_test.go owner_helpers1467_test.go studies/3860/out
