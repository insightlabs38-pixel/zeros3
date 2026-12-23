#!/bin/bash
# Price actual program-cache budgets on retire-all, also disabled.
set -euo pipefail
unset AUTH NOTRACE HOLD HISTORY2 SIDE PRIME_LONG FOOTPRINT
export ZEROS3_G1_RETIRE_ALL=1 OBSERVE_XD=1
export CASES='exe/3111/2/64 exe/5107/1/36 bulk/1537/3/96'
for m in 16 0 64 64 0 16; do
 echo "arm=m$m AUTH=0 HOLD=0 NOTRACE=0 set=budget"
 ZEROS3_XD_PROG_CACHE_MIB=$m "$1" -test.run '^TestAstraLab$'
done
