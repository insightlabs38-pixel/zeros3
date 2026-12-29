#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume
base=/workspace/scratch/59970b1bf780
export PATH="$base/zs-dot.xdz0Ui/toolchain/go/bin:$PATH" GOCACHE=/tmp/zs-resume/cache TMPDIR="$base/zs-native-stage-tmp"
exec 9>/tmp/native-stage-0329.lock;flock 9
test ! -f studies/3963/out/qualification.exit || exit 0
test "$(cat studies/3958/out/qualification.exit)" = 0
blob=1baf52aba7b0f17a40d9b176629462465becff13
test "$(git hash-object /tmp/zs-base235/zeros3.go)" = "$blob"
python studies/3963/materialize.py /tmp/zs-base235/zeros3.go
test "$(git hash-object studies/3963/native.patch)" = "1474306da238fde628868671988766e3ccf97bf0"
bash recovery-support/qualify-independent-large-holdout-granular-resume-20261229.sh /tmp/zs-base235/zeros3.go "$blob" studies/3963 '^TestBacklogNativeDirectIndexedPacks3963$' producer_guard235_test.go owner_helpers1467_test.go studies/3963/out
