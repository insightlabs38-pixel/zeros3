#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume
base=/workspace/scratch/59970b1bf780
export PATH="$base/zs-dot.xdz0Ui/toolchain/go/bin:$PATH" GOCACHE=/tmp/zs-resume/cache TMPDIR="$base/zs-native-stage-tmp"
exec 9>/tmp/native-stage-0329.lock;flock 9
if test -f studies/3634/out/qualification.exit;then exit 0;fi
test "$(cat studies/3633/out/qualification.exit)" = 0
if ! test -f "$base/zs-bcj-cross3618/gofmt-arm64-a";then bash studies/3618/producer.sh;fi
python studies/3634/materialize.py /tmp/zs-base235/zeros3.go
bash recovery-support/qualify-independent-large-holdout-early-checkpoint-20261229.sh /tmp/zs-base235/zeros3.go 1baf52aba7b0f17a40d9b176629462465becff13 studies/3634 '^TestBacklog(CompiledDescriptor|NativeCompiledBitPatch|NativeCompiledDetached)3634$' producer_guard235_test.go owner_helpers1467_test.go studies/3634/out
