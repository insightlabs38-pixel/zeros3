#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume;base=/workspace/scratch/59970b1bf780
export PATH="$base/zs-dot.xdz0Ui/toolchain/go/bin:$PATH" GOCACHE=/tmp/zs-resume/cache TMPDIR="$base/zs-native-stage-tmp" ZS_GO_ROOT="$base/zs-dot.xdz0Ui/toolchain/go" GOTOOLCHAIN=local GOPROXY=off GOMAXPROCS=2
exec 9>/tmp/native-stage-0329.lock;flock 9
test ! -f studies/4952/out/qualification.exit || exit 0
test "$(cat studies/4951/out/reference.exit)" = 0
test "$(cat studies/4953/out/reference.exit)" = 0
# A passed exactness reference is not evidence of a worthwhile service gain.
test "$(cat studies/4953/out/acceptance-decision.txt 2>/dev/null)" = qualify
test "$(cat studies/4952/out/preflight.exit)" = 0
test "$(git hash-object /tmp/zs-base235/zeros3.go)" = 1baf52aba7b0f17a40d9b176629462465becff13
python studies/4952/transform.py /tmp/zs-base235/zeros3.go
bash recovery-support/qualify-independent-large-holdout-granular-resume-20261229.sh /tmp/zs-base235/zeros3.go 1baf52aba7b0f17a40d9b176629462465becff13 studies/4952 '^Test(VerifiedBodyVictims4952|VerifiedBodyVictimAlloc4952|MA13VerifiedReplaySigned4951)$' producer_guard235_test.go owner_helpers1467_test.go studies/4952/out
