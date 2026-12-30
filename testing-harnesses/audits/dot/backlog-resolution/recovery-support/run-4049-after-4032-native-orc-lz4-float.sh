#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume
base=/workspace/scratch/59970b1bf780
export PATH="$base/zs-dot.xdz0Ui/toolchain/go/bin:$PATH" GOCACHE=/tmp/zs-resume/cache TMPDIR="$base/zs-native-stage-tmp" PYTHONDONTWRITEBYTECODE=1 PYTHONPATH="$base/zs-array2093-vendor:$base/zs-datafusion3943-vendor:$base/zs-pyorc4000-vendor"
exec 9>/tmp/native-stage-0329.lock;flock 9
test ! -f studies/4049/out/qualification.exit || exit 0
test "$(cat studies/4032/out/qualification.exit)" = 0
test "$(cat studies/4048/out/compare.exit)" = 0
w=$(mktemp -d "$TMPDIR/orc4049.XXXXXX");trap 'rm -rf "$w"' EXIT
mkdir "$w/input"
python studies/4048/experiment.py "$w/input" >"$w/witness.json";cmp studies/4048/out/result.json "$w/witness.json"
export ZS4049_INPUT="$w/input"
cp /tmp/zs-base235/zeros3.go "$w/zeros3.go"
(cd "$w";patch --fuzz=0 -p1 </tmp/zs-resume/studies/4005/out/candidate.patch;patch --fuzz=0 -p1 </tmp/zs-resume/studies/4015/out/candidate.patch;patch --fuzz=0 -p1 </tmp/zs-resume/studies/4032/out/candidate.patch)
blob=3b775b773d47bf145cc9cc3aba2038c3eadbf8ab
test "$(git hash-object "$w/zeros3.go")" = "$blob"
python studies/4049/materialize.py "$w/zeros3.go"
test "$(git hash-object studies/4049/native.patch)" = 99afa22b37fec371d0a4f115d4ff0f6e81db730e
bash recovery-support/qualify-independent-large-holdout-granular-resume-20261229.sh "$w/zeros3.go" "$blob" studies/4049 '^TestBacklogNativeORCFloatGroup4049$' producer_guard235_test.go owner_helpers1467_test.go studies/4049/out
