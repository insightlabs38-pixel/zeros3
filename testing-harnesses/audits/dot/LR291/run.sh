#!/usr/bin/env bash
set -euo pipefail
d=${1:?scratch root};o="$d/lr291";p="$d/ma591"
exec 9>"$d/.small-native-compiler.lock";flock 9
export GOCACHE="$d/cache-resume" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local LR291_DATA="$o/input"
go="$d/toolchain/go/bin/go"
mkdir -p "$o/native";test -s "$o/native/zeros3.go"||cp -al "$p/native/." "$o/native/"
cd "$o/native"
sha256sum -c "$p/raw/source.sha256"
cp "$o/code/lr291_typed_native_linux_test.go" .
wheel="$d/ma495/wheels/pyarrow-22.0.0-cp312-cp312-manylinux_2_28_x86_64.whl"
sha256sum "$wheel">"$o/raw/arrow-wheel.sha256"
grep -q "^c6c791b09c57ed76a18b03f2631753a4960eefbbca80f846da8baefc6491fcfe " "$o/raw/arrow-wheel.sha256"
(cd "$d/lr290";sha256sum -c "$d/lr289-result-ma590-lr290-plan-stage/testing-harnesses/audits/dot/LR290/input-identities.sha256") >"$o/raw/original-inputs.log"
if ! test -s "$o/raw/typed-inputs.tsv";then
 tmp=$(mktemp -d); trap 'rm -rf -- "$tmp"' EXIT
 python3 -m pip install --no-index --no-deps --target "$tmp" "$wheel" >"$o/raw/pip.log" 2>&1
 PYTHONPATH="$tmp" python3 "$o/code/write_typed_derivatives.py" "$d/lr290/input" "$o/input" >"$o/raw/typed-inputs.tsv"
fi
"$go" test -c -o "$o/raw/lr291.test" >"$o/raw/compile.log" 2>&1
"$o/raw/lr291.test" -test.run '^TestLR291TypedNativeValueStreams$' -test.v -test.count=1 >"$o/raw/native.log" 2>&1
python3 "$o/code/prepare_model.py" "$d/lr290/code/decimal_frames.py" "$o/raw/actual_typed_model.py"
python3 "$o/raw/actual_typed_model.py" "$o/input" >"$o/raw/typed-rate.tsv" 2>"$o/raw/model-identity.jsonl"
