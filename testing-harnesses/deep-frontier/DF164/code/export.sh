#!/bin/bash
# export.sh DIR ROUNDS: bundle exports of the hold-out stores, pin (labbase) and candidate (labnew2) interleaved
cd "$1"; for r in $(seq "$2"); do for link in "20 1000" "80 100"; do set -- $link; for k in cdc auth strong; do for x in base=labbase new=labnew2; do
DF164_RTT=$1 DF164_MBIT=$2 DF164_ARM=${x%%=*} DF164_READ=$PWD/st/hold-$k timeout 200 ./${x#*=} -test.run TestDF164LabExport 2>&1 | grep -E '^\{|FAIL|_test.go'; done; done; done; done
