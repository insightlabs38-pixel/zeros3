#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."; root="$PWD";impl="$root/lr293";d=$(dirname "$root")
exec 9>"$d/.small-native-compiler.lock";flock 9
wheel=pyarrow-22.0.0-cp312-cp312-manylinux_2_28_x86_64.whl
(cd "$impl";printf '%s  %s\n' c6c791b09c57ed76a18b03f2631753a4960eefbbca80f846da8baefc6491fcfe "$wheel"|sha256sum -c)
cd "$root";sha256sum -c expected-f64.sha256
mkdir -p "$impl/data" "$impl/lab"
tmp=$(mktemp -d);trap 'rm -rf -- "$tmp"' EXIT
python3 -m pip install --no-index --no-deps --target "$tmp" "$impl/$wheel" >"$impl/pip.log" 2>&1
PYTHONPATH="$tmp" python3 "$impl/write_typed_derivatives.py" "$root/inputs" "$impl/data" >"$impl/derived.tsv"
cmp "$impl/derived.tsv" "$impl/typed-inputs.tsv"
printf '%s  %s\n' ce61f6f9048012082fe0db480bc6780c1ca3b0edeb481841a12e3a48502fc4f3 "$root/chain50/zeros3.go"|sha256sum -c
cp "$root/chain50/zeros3.go" "$impl/lab/"
python3 "$impl/prepare_codec.py" "$root/code/native_float_frames.go" "$impl/lab/probe.go"
cp "$impl/lr293_native_leaf_test.go" "$impl/lab/"
export GOCACHE="$d/cache" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local LR293_DATA="$impl/data"
cd "$impl/lab"
"$d/toolchain/go/bin/go" test -v -run '^TestLR293NativeLeafRate$' -count=1 zeros3.go probe.go lr293_native_leaf_test.go >"$impl/probe.log" 2>&1
