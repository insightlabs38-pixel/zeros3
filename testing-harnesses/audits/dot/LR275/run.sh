#!/usr/bin/env bash
set -euo pipefail
d=${1:?scratch root}; o="$d/lr275"
exec 9>"$d/.small-native-compiler.lock"; flock 9
mkdir -p "$o/native"
test -s "$o/native/zeros3.go" || cp -al "$d/ma541/native/." "$o/native/"
cd "$o/native"; sha256sum -c "$d/ma541/raw/source.sha256"
cp "$o/code/lr275_history_rank_test.go" .
export GOCACHE="$d/cache-resume" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local LR275_INPUT="$d/lr254/input"
(cd "$LR275_INPUT"; sha256sum curl-8.{20,21,22,23}.0.tar.gz lua-5.4.{6,7,8,9}.tar.gz) >"$o/raw/input.sha256"
"$d/toolchain/go/bin/go" test -run '^TestLR275HistoryRank$' -count=1 -v >"$o/raw/rank.log" 2>&1
