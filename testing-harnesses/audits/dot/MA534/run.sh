#!/usr/bin/env bash
set -euo pipefail
d=${1:?scratch root};o="$d/ma534"
exec 9>"$d/.small-native-compiler.lock";flock 9
mkdir -p "$o/native"
test -s "$o/native/zeros3.go" || cp -al "$d/ma519/native/." "$o/native/"
cd "$o/native"
(cd "$d/ma519/native"; sha256sum -c "$d/ma519/raw/source.sha256")
cp "$d/ma519/native/zeros3.go" independent.tmp;mv independent.tmp zeros3.go
git apply --no-index --check "$o/code/ma534-prefix-point-lookup.patch"
git apply --no-index "$o/code/ma534-prefix-point-lookup.patch"
sha256sum zeros3.go >"$o/raw/before-id.sha256"
cp "$o/code/ma534_frontcoded_point_test.go" .
export GOCACHE="$d/cache-resume" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local MA534_INPUTS="$d/lr254/input"
go="$d/toolchain/go/bin/go"
(cd "$MA534_INPUTS";sha256sum curl-8.21.0.tar.gz lua-5.4.9.tar.gz)> "$o/raw/input.sha256"
ZEROS3_PRODUCER_UPDATE=1 "$go" test -run '^TestDF45ProducerIdentity$' -count=1 >"$o/raw/identity-refresh.log" 2>&1
sha256sum zeros3.go >"$o/raw/source.sha256"
"$go" test -c -o "$o/raw/native.test" >"$o/raw/compile.log" 2>&1
"$o/raw/native.test" -test.run '^(TestDF45ProducerIdentity|TestMA534FrontcodedPoints|TestNamespaceGenerationAgainstModel|TestNamespaceGenerationOpensLazily|TestNamespaceCheckpointMatchesHistoryMultipartAndTail|TestListObjectsV2_LexicalOrderingAndUnicode)$' -test.v -test.count=1 >"$o/raw/exact.log" 2>&1
GOMAXPROCS=1 "$o/raw/native.test" -test.run '^$' -test.bench '^BenchmarkMA534FrontcodedPoints$' -test.benchtime=250ms -test.count=5 >"$o/raw/bench.log" 2>&1
