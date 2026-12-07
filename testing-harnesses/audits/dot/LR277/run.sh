#!/usr/bin/env bash
set -euo pipefail
d=${1:?scratch root};o="$d/lr277";top="$d/ma555"
exec 9>"$d/.small-native-compiler.lock";flock 9
mkdir -p "$o/native"
test -s "$o/native/zeros3.go" || cp -al "$top/native/." "$o/native/"
cd "$o/native"
if test "${LR277_RESUME:-0}" = 1;then
 sha256sum -c "$o/raw/source.sha256"
else
cd "$o/native";sha256sum -c "$top/raw/source.sha256"
cp zeros3.go independent.tmp;mv independent.tmp zeros3.go
git apply --no-index --check "$o/code/lr277-observe-managed-windows.patch"
git apply --no-index "$o/code/lr277-observe-managed-windows.patch"
sha256sum zeros3.go >"$o/raw/source.sha256"
fi
cp "$o/code/lr277_managed_window_census_test.go" .
export GOCACHE="$d/cache-resume" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local LR277_INPUT="$o/input"
"$d/toolchain/go/bin/go" test -run '^TestLR277ManagedWindowGeometry$' -v -count=1 >"$o/raw/geometry.log" 2>&1
