#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume
base=/workspace/scratch/59970b1bf780
export PATH="$base/zs-dot.xdz0Ui/toolchain/go/bin:$PATH" GOCACHE=/tmp/zs-resume/cache TMPDIR="$base/zs-native-stage-tmp" PYTHONPATH="$base/zs-datafusion3943-vendor:$base/zs-array2093-vendor"
exec 9>/tmp/native-stage-0329.lock;flock 9
test ! -f studies/3948/out/qualification.exit || exit 0
if ! python -c 'import datafusion; assert datafusion.__version__=="56.0.0"';then
 mkdir -p "$base/zs-datafusion3943-wheels"
 python -m pip download --no-deps --no-cache-dir -d "$base/zs-datafusion3943-wheels" datafusion==56.0.0
 whl="$base/zs-datafusion3943-wheels/datafusion-56.0.0-cp310-abi3-manylinux_2_28_x86_64.whl";test "$(sha256sum "$whl"|cut -d' ' -f1)" = 323e5b8a2a17f995cccdf066675a5ac01ac4dc95bdc5969f64896b87f6a86a6f
 python -m pip install --no-deps --no-cache-dir --target "$base/zs-datafusion3943-vendor" "$whl"
fi
w=$(mktemp -d "$TMPDIR/noaa3948.XXXXXX");trap 'rm -rf "$w"' EXIT
cp /tmp/zs-base235/zeros3.go "$w/zeros3.go";(cd "$w";patch --fuzz=0 -p1 </tmp/zs-resume/studies/3163/out/candidate.patch)
blob=04b8e6274dd69d4e1e85623fc097f527bd67c34c;test "$(git hash-object "$w/zeros3.go")" = "$blob"
mkdir "$w/inputs";python studies/3947/replay_canonical.py "$w/inputs" >"$w/producer.json";cmp studies/3947/out/result.json "$w/producer.json"
python studies/3948/scopes.py "$w/inputs" >"$w/scopes.json";cmp studies/3948/out/scopes.json "$w/scopes.json"
export ZS3948_INPUT="$w/inputs"
bash recovery-support/qualify-reference.single-20261226T1617.sh "$w/zeros3.go" "$blob" studies/3948 '^TestBacklogNativeNOAAALPVectorReference3948$' owner_helpers1467_test.go studies/3948/out
