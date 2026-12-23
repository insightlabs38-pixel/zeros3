#!/bin/bash
# Fresh processes alternating within round. Trace-off assesses cost of atomic counters.
set -eu
a=$1 b=$2
run() {
  echo "arm=$1 HOLD=${HOLD:-0} NOTRACE=${NOTRACE:-0} AUTH=${AUTH:-0}"
  if [[ $1 = A ]]; then bin=$a; else bin=$b; fi
  "$bin" -test.run '^TestAstraLab$'
}
export CASES='exe/0/1/1 bulk/0/1/56 exe/0/1/40 exe/8192/4/80'
for arm in A B B A A B; do run "$arm"; done
export NOTRACE=1
for arm in B A; do run "$arm"; done
unset NOTRACE
export CASES='exe/5301/1/100 exe/0/1/48 exe/6144/3/96 exe/5120/1/60+scrub'
export HOLD=1
for arm in B A A B B A; do run "$arm"; done
unset HOLD
export AUTH=1
export CASES='hist4/0/1/24 hist3/64/4/160 exe/0/1/20'
for arm in A B; do run "$arm"; done
