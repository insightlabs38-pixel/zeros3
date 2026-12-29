#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume
base=/workspace/scratch/59970b1bf780
export PATH="$base/zs-dot.xdz0Ui/toolchain/go/bin:$PATH" GOCACHE=/tmp/zs-resume/cache TMPDIR="$base/zs-native-stage-tmp"
exec 9>/tmp/native-stage-0329.lock;flock 9
if test -f studies/3843/out/qualification.exit;then exit 0;fi
test "$(cat studies/3821/out/qualification.exit)" = 0
test "$(git hash-object /tmp/zs-base235/zeros3.go)" = 1baf52aba7b0f17a40d9b176629462465becff13
cmp studies/3843/regression_test.go studies/3821/regression_test.go
python studies/3843/materialize.py /tmp/zs-base235/zeros3.go
bash recovery-support/qualify-independent-large-holdout-granular-resume-20261229.sh /tmp/zs-base235/zeros3.go 1baf52aba7b0f17a40d9b176629462465becff13 studies/3843 '^TestBacklogNative(WideRemove3821|PagedRemoveFault3843)$' producer_guard235_test.go owner_helpers1467_test.go studies/3843/out
