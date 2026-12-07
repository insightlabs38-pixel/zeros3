#!/usr/bin/env bash
set -euo pipefail
d=${1:?scratch root}; o="$d/ma547"; before="$d/ma541"
exec 9>"$d/.small-native-compiler.lock"; flock 9
mkdir -p "$o/native"
test -s "$o/native/zeros3.go" || cp -al "$before/native/." "$o/native/"
cd "$o/native"; sha256sum -c "$before/raw/source.sha256"
cp "$o/code/ma547_namespace_open_cost_linux_test.go" .
export GOCACHE="$d/cache-resume" GOMAXPROCS=1 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local MA538_INPUTS="$before/input"
"$d/toolchain/go/bin/go" test -v -run '^TestMA547NamespaceValidationCost$' -count=1 > "$o/raw/census.log" 2>&1
