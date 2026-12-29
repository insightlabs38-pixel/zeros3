#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume
base=/workspace/scratch/59970b1bf780
export PATH="$base/zs-dot.xdz0Ui/toolchain/go/bin:$PATH" GOCACHE=/tmp/zs-resume/cache TMPDIR="$base/zs-native-stage-tmp"
exec 9>/tmp/native-stage-0329.lock;flock 9
if test -f studies/3899/out/qualification.exit;then exit 0;fi
test "$(cat studies/3895/out/qualification.exit)" = 0
blob=1baf52aba7b0f17a40d9b176629462465becff13;test "$(git hash-object /tmp/zs-base235/zeros3.go)" = "$blob"
python studies/3899/materialize.py /tmp/zs-base235/zeros3.go;test "$(git hash-object studies/3899/native.patch)" = 3462b19f0eebd07ae8997e3391f89b70f7d4672f
cmp studies/3899/stock_oracle_test.go studies/3895/regression_test.go
bash recovery-support/qualify-independent-large-holdout-granular-resume-20261229.sh /tmp/zs-base235/zeros3.go "$blob" studies/3899 '^TestBacklogNative(ExactPathDeps3895|PathHistoryAPI3899)$' producer_guard235_test.go owner_helpers1467_test.go studies/3899/out
