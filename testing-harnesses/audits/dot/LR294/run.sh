#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."
r="$PWD";d=$(dirname "$r");o="$r/lr294"
exec 9>"$d/.small-native-compiler.lock";flock 9
printf '%s  %s\n' c00b803081a5c797cd5e4b83700a9810b38d53d9d84e01917e090e1fdbc81031 "$o/uci-har.zip"|sha256sum -c
wheel="$r/lr293/pyarrow-22.0.0-cp312-cp312-manylinux_2_28_x86_64.whl"
printf '%s  %s\n' c6c791b09c57ed76a18b03f2631753a4960eefbbca80f846da8baefc6491fcfe "$wheel"|sha256sum -c
if ! test -s "$o/uci-inner.zip";then unzip -p "$o/uci-har.zip" 'UCI HAR Dataset.zip' >"$o/uci-inner.zip";fi
tmp=$(mktemp -d);trap 'rm -rf -- "$tmp"' EXIT
mkdir -p "$o/data" "$o/lab"
cp -al "$r/lr293/data/." "$o/data/"
python3 -m pip install --no-index --no-deps --target "$tmp" "$wheel" >"$o/pip.log" 2>&1
PYTHONPATH="$tmp" python3 "$o/write_har.py" "$o/uci-inner.zip" "$o/data" >"$o/har.sha256"
printf '%s  %s\n' ce61f6f9048012082fe0db480bc6780c1ca3b0edeb481841a12e3a48502fc4f3 "$r/chain50/zeros3.go"|sha256sum -c
cp "$r/chain50/zeros3.go" "$r/lr293/lab/probe.go" "$o/paid_linux_test.go" "$o/lab/"
export GOCACHE="$d/cache" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local LR294_DATA="$o/data"
cd "$o/lab"
"$d/toolchain/go/bin/go" test -v -run '^TestLR294PaidPackRate$' -count=1 zeros3.go probe.go paid_linux_test.go >"$o/probe.log" 2>&1
