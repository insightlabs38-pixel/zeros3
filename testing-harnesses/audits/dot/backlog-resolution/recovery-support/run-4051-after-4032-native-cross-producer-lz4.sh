#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume
base=/workspace/scratch/59970b1bf780
export PATH="$base/zs-dot.xdz0Ui/toolchain/go/bin:$PATH" GOCACHE=/tmp/zs-resume/cache TMPDIR="$base/zs-native-stage-tmp" PYTHONDONTWRITEBYTECODE=1 PYTHONPATH="$base/zs-array2093-vendor:$base/zs-datafusion3943-vendor:$base/zs-pyorc4000-vendor"
exec 9>/tmp/native-stage-0329.lock;flock 9
test ! -f studies/4051/out/qualification.exit || exit 0
test "$(cat studies/4032/out/qualification.exit)" = 0
test "$(cat studies/4041/out/qualification.exit)" = 0
test "$(cat studies/4048/out/compare.exit)" = 0
test "$(cat studies/4050/out/compare.exit)" = 0
test "$(cat studies/4053/out/compare.exit)" = 0
test "$(cat studies/4054/out/compare.exit)" = 0
test "$(cat studies/4055/out/compare.exit)" = 0
w=$(mktemp -d "$TMPDIR/orc4051.XXXXXX");trap 'rm -rf "$w"' EXIT
mkdir "$w/input"
jar="$base/zs-orc-java4045/orc-tools-2.3.1-uber.jar"
if test ! -f "$jar";then jar="$w/orc-tools-2.3.1-uber.jar";python studies/4045/acquire.py "$jar" >"$w/vendor.json";cmp studies/4045/out/vendor.json "$w/vendor.json";fi
python studies/4051/witness.py "$w/input" "$jar" full >"$w/witness.json";cmp studies/4051/out/witness-full.json "$w/witness.json"
export ZS4051_INPUT="$w/input"
cp /tmp/zs-base235/zeros3.go "$w/zeros3.go"
(cd "$w";patch --fuzz=0 -p1 </tmp/zs-resume/studies/4005/out/candidate.patch;patch --fuzz=0 -p1 </tmp/zs-resume/studies/4015/out/candidate.patch;patch --fuzz=0 -p1 </tmp/zs-resume/studies/4032/out/candidate.patch)
blob=3b775b773d47bf145cc9cc3aba2038c3eadbf8ab
test "$(git hash-object "$w/zeros3.go")" = "$blob"
python studies/4051/materialize.py "$w/zeros3.go"
test "$(git hash-object studies/4051/native.patch)" = 60168a16a3d719b8ff825e50ee35e594a912c468
bash recovery-support/qualify-independent-large-holdout-granular-resume-20261229.sh "$w/zeros3.go" "$blob" studies/4051 '^TestBacklogNativeORCFloatGroup4051$' producer_guard235_test.go owner_helpers1467_test.go studies/4051/out
