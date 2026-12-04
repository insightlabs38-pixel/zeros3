#!/usr/bin/env bash
set -euo pipefail
export GOGC=100 GOMEMLIMIT=off GOMAXPROCS=2
mkdir -p writer-raw
./writer.test -test.v -test.run '^TestLR13WriterKeepsCloseOwnership$' > writer-raw/ownership.log
for r in 1 2 3; do
  for f in go-1 kube-1 python-1; do
    if ((r%2)); then arms='selected writer'; else arms='writer selected'; fi
    for a in $arms; do
      LR13_FAMILY="$f" LR13_TOPO=split LR13_LANE=primary ./"$a.test" -test.v -test.run '^TestLR13Cell$' > "writer-raw/$f-$r-$a.log"
    done
  done
done
LR13_FAMILY=kube-1 LR13_TOPO=split LR13_LANE=primary ./writer.test -test.v -test.run '^TestLR13Cell$' -test.memprofile=profiles/writer.heap -test.memprofilerate=65536 >profiles/writer.log
"$GO" tool pprof -top -alloc_space -nodecount=18 ./writer.test profiles/writer.heap >profiles/writer.alloc.txt
