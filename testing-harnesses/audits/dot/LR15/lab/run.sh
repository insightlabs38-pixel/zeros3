#!/usr/bin/env bash
set -euo pipefail
go=$1
phase=$2
export GOMAXPROCS=4 GOGC=100 GOMEMLIMIT=off
mkdir -p raw
if [[ "$phase" == build ]];then
 cp base.go.txt zeros3.go
 "$go" test -c -o lr15.test zeros3.go lr15_*_test.go >raw/build.log 2>&1
elif [[ "$phase" == screen || "$phase" == holdout ]];then
 LR15_PHASE="$phase" ./lr15.test -test.v -test.run '^TestLR15Matrix$' -test.timeout=8m >"raw/$phase-matrix.log"
 LR15_PHASE="$phase" ./lr15.test -test.v -test.run '^TestLR15EpochReuse$' -test.timeout=4m >"raw/$phase-epoch.log"
 LR15_PHASE="$phase" ./lr15.test -test.v -test.run '^TestLR15Disk$' -test.timeout=5m >"raw/$phase-disk.log"
elif [[ "$phase" == race ]];then
 "$go" test -race -c -o lr15-race.test zeros3.go lr15_*_test.go >raw/race-build.log 2>&1
 LR15_PHASE=screen ./lr15-race.test -test.v -test.run '^TestLR15(Matrix|Disk|EpochReuse)$' -test.timeout=5m >raw/race.log
else exit 2
fi
