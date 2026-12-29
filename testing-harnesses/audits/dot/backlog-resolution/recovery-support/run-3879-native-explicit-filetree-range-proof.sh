#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume
base=/workspace/scratch/59970b1bf780
export PATH="$base/zs-dot.xdz0Ui/toolchain/go/bin:$PATH" GOCACHE=/tmp/zs-resume/cache TMPDIR="$base/zs-native-stage-tmp"
exec 9>/tmp/native-stage-0329.lock;flock 9
if test -f studies/3879/out/qualification.exit;then exit 0;fi
test "$(cat studies/3868/out/qualification.exit)" = 0
blob=1baf52aba7b0f17a40d9b176629462465becff13;test "$(git hash-object /tmp/zs-base235/zeros3.go)" = "$blob"
test "$(git hash-object studies/3879/stock_oracle_test.go)" = c1acbccc674ffaf058ebcd6f8ec8adb2cb7cc52e
cmp studies/3879/stock_oracle_test.go studies/3839/regression_test.go
w=$(mktemp -d "$TMPDIR/proof3840.XXXXXX");trap 'rm -rf "$w"' EXIT
if ! test -f "$base/zs-pq-wide-mixed3731/cols256-rg8-mixed.parquet";then PYTHONPATH="$base/zs-array2093-vendor" python studies/3731/producer.py "$base" >"$w/3731.json";cmp studies/3731/out/producer.json "$w/3731.json";fi
PYTHONPATH="$base/zs-array2093-vendor" python studies/3837/producer.py studies/3731/out/producer.json >"$w/3837.json";cmp studies/3837/out/producer.json "$w/3837.json"
python studies/3879/materialize.py /tmp/zs-base235/zeros3.go
test "$(git hash-object studies/3879/native.patch)" = 9111259b4e3cb6c4962ea9c474917a945eaf4703
bash recovery-support/qualify-independent-large-holdout-granular-resume-20261229.sh /tmp/zs-base235/zeros3.go "$blob" studies/3879 '^TestBacklogNative(ExplicitRangeProof3879|ParquetIncrementalProof3839)$' producer_guard235_test.go owner_helpers1467_test.go studies/3879/out
