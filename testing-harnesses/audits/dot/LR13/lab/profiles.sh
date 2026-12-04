#!/usr/bin/env bash
set -euo pipefail
go=$1
mkdir -p profiles
for a in stock selected;do
    LR13_FAMILY=kube-1 LR13_TOPO=split LR13_LANE=primary GOMAXPROCS=2 GOGC=100 GOMEMLIMIT=off \
      ./"$a.test" -test.v -test.run '^TestLR13Cell$' -test.memprofile="profiles/$a.heap" -test.memprofilerate=65536 >"profiles/$a.log"
    "$go" tool pprof -top -alloc_space -nodecount=18 "./$a.test" "profiles/$a.heap" >"profiles/$a.alloc.txt"
done
