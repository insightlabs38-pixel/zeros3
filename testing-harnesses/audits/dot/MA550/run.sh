#!/usr/bin/env bash
set -euo pipefail
d=${1:?scratch root};o="$d/ma550"
bash "$o/code/generate.sh" "$d"
exec 9>"$d/.small-native-compiler.lock";flock 9
mkdir -p "$o/native"
test -s "$o/native/zeros3.go" || cp -al "$d/ma541/native/." "$o/native/"
cd "$o/native";sha256sum -c "$d/ma541/raw/source.sha256"
cp "$o/code/ma550_plain_variable_census_linux_test.go" .
export GOCACHE="$d/cache-resume" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local MA550_DATA="$o/data"
"$d/toolchain/go/bin/go" test -v -run '^TestMA550PlainVariableScope$' -count=1 >"$o/raw/census.log" 2>&1
