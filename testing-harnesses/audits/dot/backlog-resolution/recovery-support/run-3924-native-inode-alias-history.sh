#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume
base=/workspace/scratch/59970b1bf780
export PATH="$base/zs-dot.xdz0Ui/toolchain/go/bin:$PATH" GOCACHE=/tmp/zs-resume/cache TMPDIR="$base/zs-native-stage-tmp"
exec 9>/tmp/native-stage-0329.lock;flock 9
test ! -f studies/3924/out/qualification.exit || exit 0
test "$(cat studies/3911/out/qualification.exit)" = 0
blob=1baf52aba7b0f17a40d9b176629462465becff13;test "$(git hash-object /tmp/zs-base235/zeros3.go)" = "$blob"
python studies/3924/materialize.py /tmp/zs-base235/zeros3.go;test "$(git hash-object studies/3924/native.patch)" = e59fb796317cd1142a4d7d2f83e9734c7fed91d3
cmp studies/3924/stock_oracle_test.go studies/3911/regression_test.go
bash recovery-support/qualify-independent-large-holdout-granular-resume-20261229.sh /tmp/zs-base235/zeros3.go "$blob" studies/3924 '^TestBacklog(NativeAliasHistory3924|SelectiveIdentityAliasHistory3911)$' producer_guard235_test.go owner_helpers1467_test.go studies/3924/out
