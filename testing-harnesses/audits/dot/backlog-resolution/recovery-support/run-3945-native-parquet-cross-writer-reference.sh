#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume
base=/workspace/scratch/59970b1bf780
export PATH="$base/zs-dot.xdz0Ui/toolchain/go/bin:$PATH" GOCACHE=/tmp/zs-resume/cache TMPDIR="$base/zs-native-stage-tmp" PYTHONPATH="$base/zs-datafusion3943-vendor:$base/zs-array2093-vendor"
exec 9>/tmp/native-stage-0329.lock;flock 9
test ! -f studies/3945/out/qualification.exit || exit 0
if ! python -c 'import datafusion; assert datafusion.__version__=="56.0.0"';then
 mkdir -p "$base/zs-datafusion3943-wheels"
 python -m pip download --no-deps --no-cache-dir -d "$base/zs-datafusion3943-wheels" datafusion==56.0.0
 whl="$base/zs-datafusion3943-wheels/datafusion-56.0.0-cp310-abi3-manylinux_2_28_x86_64.whl";test "$(sha256sum "$whl"|cut -d' ' -f1)" = 323e5b8a2a17f995cccdf066675a5ac01ac4dc95bdc5969f64896b87f6a86a6f
 python -m pip install --no-deps --no-cache-dir --target "$base/zs-datafusion3943-vendor" "$whl"
fi
w=$(mktemp -d "$TMPDIR/crosswriter3945.XXXXXX");trap 'rm -rf "$w"' EXIT
for id in 3912 3943 3944;do mkdir "$w/$id";python "studies/$id/experiment.py" "$w/$id" >"$w/$id.json";cmp "studies/$id/out/result.json" "$w/$id.json";done
export ZS3945_INPUT="$w"
bash recovery-support/qualify-reference.single-20261226T1617.sh /tmp/zs-base235/zeros3.go 1baf52aba7b0f17a40d9b176629462465becff13 studies/3945 '^TestBacklogNativeParquetCrossWriter3945$' owner_helpers1467_test.go studies/3945/out
