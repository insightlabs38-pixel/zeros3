#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume
base=/workspace/scratch/59970b1bf780
export PATH="$base/zs-dot.xdz0Ui/toolchain/go/bin:$PATH" GOCACHE=/tmp/zs-resume/cache TMPDIR="$base/zs-native-stage-tmp" PYTHONDONTWRITEBYTECODE=1 PYTHONPATH="$base/zs-array2093-vendor:$base/zs-datafusion3943-vendor:$base/zs-pyorc4000-vendor"
exec 9>/tmp/native-stage-0329.lock;flock 9
test ! -f studies/4042/out/qualification.exit || exit 0
test "$(cat studies/4029/out/qualification.exit)" = 0
test "$(cat studies/4041/out/qualification.exit)" = 0
test "$(cat studies/4031/out/compare.exit)" = 0
test "$(cat studies/4047/out/compare.exit)" = 0
w=$(mktemp -d "$TMPDIR/orc4042.XXXXXX");trap 'rm -rf "$w"' EXIT
mkdir "$w/input"
jar="$base/zs-orc-java4025/orc-tools-2.1.3-uber.jar"
if test ! -f "$jar";then jar="$w/orc-tools-2.1.3-uber.jar";python studies/4025/acquire.py "$jar" >"$w/vendor.json";cmp studies/4025/out/vendor.json "$w/vendor.json";fi
latest="$base/zs-orc-java4045/orc-tools-2.3.1-uber.jar"
if test ! -f "$latest";then latest="$w/orc-tools-2.3.1-uber.jar";python studies/4045/acquire.py "$latest" >"$w/latest-vendor.json";cmp studies/4045/out/vendor.json "$w/latest-vendor.json";fi
python studies/4042/witness.py "$w/input" "$jar" "$latest" >"$w/witness.json";cmp studies/4042/out/witness-latest.json "$w/witness.json"
export ZS4042_INPUT="$w/input"
cp /tmp/zs-base235/zeros3.go "$w/zeros3.go"
(cd "$w";patch --fuzz=0 -p1 </tmp/zs-resume/studies/4005/out/candidate.patch;patch --fuzz=0 -p1 </tmp/zs-resume/studies/4021/out/candidate.patch;patch --fuzz=0 -p1 </tmp/zs-resume/studies/4029/out/candidate.patch)
blob=0af1d256a7ac3e7ea973fef23fec5bf7b152c14e
test "$(git hash-object "$w/zeros3.go")" = "$blob"
python studies/4042/materialize.py "$w/zeros3.go"
test "$(git hash-object studies/4042/native.patch)" = 8865e360806b07d21f0ef3e2c342f4747649ff41
bash recovery-support/qualify-independent-large-holdout-granular-resume-20261229.sh "$w/zeros3.go" "$blob" studies/4042 '^TestBacklogNativeORCSourceOnlyCompose4042$' producer_guard235_test.go owner_helpers1467_test.go studies/4042/out
