#!/usr/bin/env bash
# holdout.sh: HOLDOUT.md. Two lanes (pack sizes) side by side; each waits on the network model, not on the processor.
cd $(dirname $0); W=${W:-/tmp/w165}; T="hot shift mix once loop rel move"
lane() { export SET=held PACK=$1 OFF=$2; ./build.sh >$W/held-$1.log 2>&1
  RTT=10 DISK_KIB=16384 OUT=$W/h$3.jsonl ./run.sh "$T" "base new" 11; RTT=10 DISK_KIB=32768 OUT=$W/h$3.jsonl ./run.sh "$T" "base new base.aa" 11
  for p in 0 1; do echo "prices $p pack $1"; L_PRICES=$p RTT=10 ./life.sh "base new"; done >$W/held-life-$1.txt 2>&1; }
lane 65536 0 1 & lane 2048 10 2 & wait
