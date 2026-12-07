#!/usr/bin/env bash
set -euo pipefail
d=${1:?scratch root};o="$d/ma543"
exec 9>"$d/.small-native-compiler.lock";flock 9
mkdir -p "$o/native"
test -s "$o/native/zeros3.go" || cp -al "$d/ma524/native/." "$o/native/"
cd "$o/native";sha256sum -c "$d/ma524/raw/source.sha256"
cp "$o/code/ma543_hard_replay_census_test.go" .
export GOCACHE="$d/cache-resume" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local
"$d/toolchain/go/bin/go" test -v -run '^TestMA543HardReplayCensus$' -count=1 > "$o/raw/census.log" 2>&1
