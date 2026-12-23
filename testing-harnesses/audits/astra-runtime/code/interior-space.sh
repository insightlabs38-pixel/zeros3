#!/bin/bash
# Separate post-GC memory probes, with an initial miss and later warm reads.
set -euo pipefail
unset SIDE HOLD AUTH HISTORY2 NOTRACE PRIME_LONG ZEROS3_WINDOW_CACHE_MIB ZEROS3_XD_PROG_CACHE_MIB VERSIONS
export ZEROS3_G1_RETIRE_ALL=1 FOOTPRINT=1 OBSERVE_XD=1 OBSERVE_WIN=1
export CASES='exe/3111/1/1 exe/3111/2/110 bulk/1537/3/96 exe/5107/1/62'
for arm in M L L M; do
 case $arm in L) bin=$1;; M) bin=$2;; esac
 echo "arm=$arm HOLD=0 AUTH=0 NOTRACE=0 set=postgc"
 "$bin" -test.run '^TestAstraLab$'
done
