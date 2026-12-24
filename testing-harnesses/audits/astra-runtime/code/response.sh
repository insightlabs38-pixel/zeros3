#!/bin/bash
# Read response throughput, first piece and per-process write syscalls.
set -euo pipefail
unset ZEROS3_G1_RETIRE_ALL AUTH HOLD NOTRACE HISTORY2 ZEROS3_PIPE_STREAMS ZEROS3_PIPE_WORKERS SIDE ZEROS3_WINDOW_CACHE_MIB PRIME_LONG
case "$3" in
 normal) export CASES='bulk/0/1/132 exe/0/1/96 exe/5037/2/144'
 order='Q R R Q';;
 bypass) export ZEROS3_WINDOW_CACHE_MIB=0 NOTRACE=1 CASES='bulk/0/1/112 exe/0/1/84 exe/5147/1/136'
 order='R Q Q R';;
 busy) export SIDE='tiny medium' CASES='exe/0/1/80 bulk/0/1/96'
 order='Q R R Q';;
 wide) export CASES='bulk/0/4/160 exe/0/4/108' ZEROS3_PIPE_STREAMS=4
 order='R Q Q R';;
 held) export HOLD=1 NOTRACE=1 CASES='exe/6145/2/100 exe/0/1/56'
 order='R Q Q R';;
 *) exit 2 ;;
esac
for arm in $order;do
 case "$arm" in Q) bin=$1;; R) bin=$2;; esac
 echo "arm=$arm HOLD=${HOLD:-0} NOTRACE=${NOTRACE:-0} AUTH=0 set=$3"
 [[ $("$bin" -test.list '^TestAstraLab$') == TestAstraLab ]]
 "$bin" -test.run '^TestAstraLab$'
done
