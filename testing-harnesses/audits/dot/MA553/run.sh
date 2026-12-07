#!/usr/bin/env bash
set -euo pipefail
d=${1:?scratch root};o="$d/ma553"
exec 9>"$d/.small-native-compiler.lock";flock 9
mkdir -p "$o/native"
test -s "$o/native/zeros3.go" || cp -al "$d/ma549/native/." "$o/native/"
cd "$o/native";sha256sum -c "$d/ma549/raw/source.sha256"
cp "$o/code/ma553_region_census_linux_test.go" "$d/lr275/code/lr275_history_rank_test.go" .
export GOCACHE="$d/cache-resume" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local LR275_INPUT="$d/lr254/input"
"$d/toolchain/go/bin/go" test -run '^TestMA553RegionCandidateCensus$' -count=1 -v >"$o/raw/rank-census.log" 2>&1
