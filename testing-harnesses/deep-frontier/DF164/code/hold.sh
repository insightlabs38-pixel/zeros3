#!/bin/bash
# hold.sh DIR OUT ROUNDS: DIR holds st/hold-{cdc,auth,strong}, corp/hold, labbase (pin) and labnew. One line per operation in OUT.
S=$1 out=$2; cd "$S"
for r in $(seq "$3"); do for link in "20 1000" "80 100" "2 1000"; do set -- $link
for k in cdc auth strong; do for x in base=labbase new=labnew again=labnew; do
DF164_SEED=$((10+r)) DF164_N=2 DF164_RTT=$1 DF164_MBIT=$2 DF164_ARM=${x%%=*} DF164_READ=$S/st/hold-$k DF164_CORPUS=$S/corp/hold DF164_OUT=$out \
  timeout 300 ./${x#*=} -test.run TestDF164LabRead -test.timeout 5m > last-hold.txt 2>&1 || { echo "FAILED $r $link $k $x"; tail -5 last-hold.txt; }
done; done; done; done
