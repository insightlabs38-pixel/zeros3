#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume
base=/workspace/scratch/59970b1bf780
export PATH="$base/zs-dot.xdz0Ui/toolchain/go/bin:$PATH" GOCACHE=/tmp/zs-resume/cache TMPDIR="$base/zs-native-stage-tmp" PYTHONDONTWRITEBYTECODE=1 PYTHONPATH="$base/zs-zarr4086-vendor:$base/zs-array2093-vendor:$base/zs-datafusion3943-vendor:$base/zs-pyorc4000-vendor"
exec 9>/tmp/native-stage-0329.lock;flock 9
test ! -f studies/4087/out/external.exit || exit 0
test "$(cat studies/4073/out/qualification.exit)" = 0
test "$(cat studies/4086/out/reference.exit)" = 0
if ! python -c 'import zarr;assert zarr.__version__=="2.18.7"' >/dev/null;then mkdir -p "$base/zs-zarr4086-vendor";python -m pip install --disable-pip-version-check --no-deps --target "$base/zs-zarr4086-vendor" -r studies/4086/requirements.txt;fi
w=$(mktemp -d "$TMPDIR/orc4087.XXXXXX");trap 'rm -rf "$w"' EXIT
mkdir "$w/input" "$w/output"
jar="$base/zs-orc-java4045/orc-tools-2.3.1-uber.jar"
if test ! -f "$jar";then jar="$w/orc-tools-2.3.1-uber.jar";python studies/4045/acquire.py "$jar" >"$w/vendor.json";cmp studies/4045/out/vendor.json "$w/vendor.json";fi
python studies/4086/producer.py "$w/input" "$jar" >"$w/manifest.json";cmp studies/4087/out/manifest.json "$w/manifest.json"
export ZS4087_INPUT="$w/input" ZS4087_OUTPUT="$w/output"
bash recovery-support/qualify-reference.single-20261226T1617.sh /tmp/zs-base235/zeros3.go 1baf52aba7b0f17a40d9b176629462465becff13 studies/4087 '^TestBacklogNativeNormalizedORC4087$' owner_helpers1467_test.go studies/4087/out
python studies/4086/verify.py "$w/output/analytics" >studies/4087/out/external.json
python - <<'PY'
import json
assert json.load(open('studies/4087/out/external.json'))==json.load(open('studies/4087/out/manifest.json'))['verified']
PY
echo 0 >studies/4087/out/external.exit
