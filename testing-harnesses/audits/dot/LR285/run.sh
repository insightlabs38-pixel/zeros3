#!/usr/bin/env bash
set -euo pipefail
d=${1:?scratch root};o="$d/lr285";p="$d/ma576"
exec 9>"$d/.small-native-compiler.lock";flock 9
mkdir -p "$o/native";test -s "$o/native/zeros3.go" || cp -al "$p/native/." "$o/native/"
cd "$o/native"
if sha256sum -c "$p/raw/source.sha256";then
 cp zeros3.go independent.tmp;mv independent.tmp zeros3.go
 git apply --no-index "$o/code/lr285-observe-structured-base-seeks.patch"
fi
sha256sum -c "$o/raw/pinned-instrumented.sha256"
cp "$o/code/lr285_signed_base_shape_linux_test.go" .
export GOCACHE="$d/cache-resume" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local MA522_DATA="$d/ma522/data" MA550_DATA="$d/ma550/data"
"$d/toolchain/go/bin/go" test -run '^TestLR285SignedStructuredBaseGeometry$' -v -count=1 >"$o/raw/shape.log" 2>&1
