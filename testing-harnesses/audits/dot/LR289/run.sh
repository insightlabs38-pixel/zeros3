#!/usr/bin/env bash
set -euo pipefail
d=${1:?scratch root};o="$d/lr289";p="$d/ma580"
exec 9>"$d/.small-native-compiler.lock";flock 9
export GOCACHE="$d/cache-resume" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local MA550_DATA="$d/ma550/data" MA492_DATA="$d/ma492/data" MA522_DATA="$d/ma522/data"
go="$d/toolchain/go/bin/go"
mkdir -p "$o/native";test -s "$o/native/zeros3.go"||cp -al "$p/native/." "$o/native/"
cd "$o/native"
sha256sum -c "$p/raw/source.sha256"
cp "$o/code/lr289_page_state_linux_test.go" .
"$go" test -c -o "$o/raw/lr289.test" >"$o/raw/compile.log" 2>&1
"$o/raw/lr289.test" -test.run '^TestLR289NativePageDescriptors$' -test.v -test.count=1 >"$o/raw/census.log" 2>&1
