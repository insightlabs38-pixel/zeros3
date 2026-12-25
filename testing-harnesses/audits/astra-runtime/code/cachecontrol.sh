#!/bin/bash
# Cold here means no reads of this serving object since process
# restart. The OS page cache and prior put are part of the experiment.
set -euo pipefail
unset AUTH HISTORY2 NOTRACE SIDE PRIME_LONG VERSIONS SAMPLE_RSS FOOTPRINT
export PERIOD_US=5000 HOLD=1 ZEROS3_G1_RETIRE_ALL=1 ZEROS3_WINDOW_CACHE_MIB=24 OBSERVE_WIN=1 OBSERVE_XD=1
export CASES='exe/0/1/1 exe/3109/2/104 exe/0/1/21 exe/3109/2/112 exe/0/1/19'
for arm in AL CN CN AL;do
 case $arm in AL) bin=$2;; CN) bin=$1;; esac
 echo "arm=$arm HOLD=1 NOTRACE=0 AUTH=0 set=reuse"
 [[ $("$bin" -test.list '^TestAstraLab$') == TestAstraLab ]]
 python3 "$(dirname "$0")/usage.py" "$bin" -test.run '^TestAstraLab$'
done
