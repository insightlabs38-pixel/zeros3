#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume
base=/workspace/scratch/59970b1bf780
export PATH="$base/zs-dot.xdz0Ui/toolchain/go/bin:$PATH" GOCACHE=/tmp/zs-resume/cache TMPDIR="$base/zs-native-stage-tmp"
exec 9>/tmp/native-stage-0329.lock;flock 9
if test -f studies/3317/out/qualification.exit;then exit 0;fi
if ! test -f studies/3316/out/qualification.exit || test "$(cat studies/3316/out/qualification.exit)" != 0 || ! test -f studies/3316/out/native-external.exit || test "$(cat studies/3316/out/native-external.exit)" != 0;then echo 'Wait for actual vector baseline';exit 0;fi
w=$(mktemp -d /tmp/zs-semantic3317.XXXXXX);trap 'rm -rf "$w"' EXIT;cp /tmp/zs-base235/zeros3.go "$w/zeros3.go"
(cd "$w";patch --fuzz=0 -p1 < /tmp/zs-resume/studies/3312/out/candidate.patch)
blob=62824bb736356e03f0631383ab2d3b884192ee3e;test "$(cat studies/3312/out/final-engine.txt)" = "$blob";test "$(git hash-object "$w/zeros3.go")" = "$blob"
bash recovery-support/restore-annotated-file3307.sh;bash recovery-support/restore-file-subsets3313.sh;bash recovery-support/restore-deep3318.sh
python studies/3317/materialize.py "$w/zeros3.go"
bash recovery-support/qualify-independent-large-holdout-20261228.sh "$w/zeros3.go" "$blob" studies/3317 '^(TestBacklogOnePassSemanticColumn3317|TestBacklogNativeParquetFileReferences3312)$' producer_guard235_test.go owner_helpers1467_test.go studies/3317/out
