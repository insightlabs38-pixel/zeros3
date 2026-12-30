#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume
base=/workspace/scratch/59970b1bf780
export PATH="$base/zs-dot.xdz0Ui/toolchain/go/bin:$PATH" GOCACHE=/tmp/zs-resume/cache TMPDIR="$base/zs-native-stage-tmp" ZS4142_INPUT="$base/zs-fastq4141" ZS4144_INPUT="$base/zs-fastq4144"
exec 9>/tmp/native-stage-0329.lock;flock 9
test ! -f studies/4142/out/qualification.exit || exit 0
test "$(cat studies/4141/out/qualification.exit)" = 0
test "$(cat studies/4142/out/preflight.exit)" = 0
test "$(cat studies/4142/out/preflight-long.exit)" = 0
bash studies/4141/acquire.sh "$ZS4142_INPUT"
(cd "$ZS4142_INPUT";sha256sum -c /tmp/zs-resume/studies/4141/out/source.sha256)
bash studies/4144/acquire.sh "$ZS4144_INPUT"
(cd "$ZS4144_INPUT";sha256sum -c /tmp/zs-resume/studies/4144/out/source.sha256)
blob=1baf52aba7b0f17a40d9b176629462465becff13
test "$(git hash-object /tmp/zs-base235/zeros3.go)" = "$blob"
python studies/4142/materialize.py /tmp/zs-base235/zeros3.go
bash recovery-support/qualify-independent-large-holdout-granular-resume-20261229.sh /tmp/zs-base235/zeros3.go "$blob" studies/4142 '^TestBacklogNativeExactFASTQBlock4142$|^TestBacklogNativeFASTQLong4142$' producer_guard235_test.go owner_helpers1467_test.go studies/4142/out
