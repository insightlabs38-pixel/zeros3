#!/usr/bin/env bash
set -euo pipefail
d=${1:?scratch root};o="$d/ma565";q="$d/ma558"
exec 9>"$d/.small-native-compiler.lock";flock 9
mkdir -p "$o/native"
test -s "$o/native/zeros3.go" || cp -al "$q/native/." "$o/native/"
cd "$o/native";sha256sum -c "$q/raw/source.sha256"
cp zeros3.go independent.tmp;mv independent.tmp zeros3.go
git apply --no-index --check "$o/code/ma565-observe-retained-coverage.patch"
git apply --no-index "$o/code/ma565-observe-retained-coverage.patch"
sha256sum zeros3.go >"$o/raw/source.sha256"
cp "$o/code/ma565_retained_coverage_linux_test.go" .
export GOCACHE="$d/cache-resume" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local LR275_INPUT="$d/lr254/input"
"$d/toolchain/go/bin/go" test -run '^TestMA565RetainedCoverage$' -v -count=1 >"$o/raw/census.log" 2>&1
