#!/bin/bash
# Both processes share the host and CPU quota. No catch-up bursts.
set -euo pipefail
unset ASTRA_SUBPROCESS ZEROS3_G1_RETIRE_ALL ZEROS3_WINDOW_CACHE_MIB ZEROS3_PIPE_WORKERS
export GOMAXPROCS=$3 PULSE_WORK=$4 PULSE_CLIENTS=$5
for arm in $6;do
 case "$arm" in
   CN|AP0) bin=$1;;
   AP|AR|AXG|AXH|BU) bin=$2;;
   *) exit 2;;
 esac
 [[ $("$bin" -test.list '^TestAstraPulse(Side)?$') == $'TestAstraPulseSide\nTestAstraPulse' ]]
 echo "arm=$arm procs=$3 work=$4 clients=$5"
 timeout 60 python3 "$(dirname "$0")/usage.py" "$bin" -test.run '^TestAstraPulse$' -test.timeout 45s
done
