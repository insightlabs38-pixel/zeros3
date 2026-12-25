#!/bin/bash
# One workload per profile. CPU begins after setup. Allocation samples include
# setup, so select only the responding goroutines for the allocation report.
set -euo pipefail
unset AUTH HISTORY2 HOLD NOTRACE ZEROS3_G1_RETIRE_ALL ZEROS3_WINDOW_CACHE_MIB ZEROS3_PIPE_WORKERS
case "$2" in
 overlap) export SIDE="tiny medium" CASES="exe/0/1/96" ;;
 retired) export ZEROS3_G1_RETIRE_ALL=1 CASES='exe/3111/2/96' ;;
 compiler) export HOLD=1 ZEROS3_G1_RETIRE_ALL=1 ZEROS3_WINDOW_CACHE_MIB=0 NOTRACE=1 OBSERVE_XD=1 CASES='exe/0/1/16' ;;
 retained) export PERIOD_US=5000 HOLD=1 ZEROS3_G1_RETIRE_ALL=1 ZEROS3_WINDOW_CACHE_MIB=32 NOTRACE=1 OBSERVE_WIN=1 OBSERVE_XD=1 CASES="exe/0/1/40" ;;
 raw) export ZEROS3_G1_RETIRE_ALL=1 ZEROS3_WINDOW_CACHE_MIB=0 NOTRACE=1 CASES='bulk/3467/1/256' ;;
 serial) export ZEROS3_PIPE_WORKERS=1 CASES='exe/0/1/128' ;;
 variable) export AUTH=1 HISTORY2=1 NOTRACE=1 CASES='hist2/3473/3/396' ;;
 *) exit 2 ;;
esac
dir=$(mktemp -d "${TMPDIR:?}/hot.XXXXXX")
echo "binary=$1 phase=$2"
PROFILE=$dir/cpu "$1" -test.run '^TestAstraLab$' -test.memprofile "$dir/heap" -test.memprofilerate 65536
go tool pprof -top -nodecount=16 "$1" "$dir/cpu"
go tool pprof -top -cum -nodecount=20 -ignore 'net/http|internal/poll' "$1" "$dir/cpu"
go tool pprof -top -alloc_space -nodecount=18 -nodefraction=0 -focus 'authObjReader|authLong|manifestReader|packRunReader|longReader|authOpenServed' "$1" "$dir/heap"
