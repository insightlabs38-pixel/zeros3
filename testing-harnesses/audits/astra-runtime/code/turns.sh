#!/bin/bash
# Repeat the affected history alone under a fixed offered request rate.
# Only change the parallelism or rate in each contrast. Include identical
# binaries in the high-load comparison to estimate drift on the host.
set -euo pipefail
unset PRIME_LONG HOLD NOTRACE ZEROS3_G1_RETIRE_ALL VERSIONS SAMPLE_RSS FOOTPRINT ZEROS3_WINDOW_CACHE_MIB
export HISTORY2=1 AUTH=1 OBSERVE_WIN=1 OBSERVE_XD=1 SIDE='tiny medium' CASES='hist4/0/4/416'
export GOMAXPROCS=3 PERIOD_US=4000
case "$3" in
 loaded) order='CN AP CX AX AX CX AP CN';;
 capacity) export GOMAXPROCS=2; order='AP CN CN AP';;
 moderate) export PERIOD_US=10000; order='CN AP AP CN';;
 *) exit 2;;
esac
for arm in $order;do
 case "$arm" in CN|CX) bin=$1;; AP|AX) bin=$2;; esac
 echo "arm=$arm HOLD=0 NOTRACE=0 AUTH=1 set=$3"
 [[ $("$bin" -test.list '^TestAstraLab$') == TestAstraLab ]]
 python3 "$(dirname "$0")/usage.py" "$bin" -test.run '^TestAstraLab$'
done
