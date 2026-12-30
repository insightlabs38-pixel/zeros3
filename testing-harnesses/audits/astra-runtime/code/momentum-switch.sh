#!/bin/bash
# Same 5153 KiB sequence before and twice after a saturated whole burst.
# Compare natural pool state with explicit GC plus scavenging between
# phases. Treat scavenging as an intervention affecting the entire heap.
set -euo pipefail
unset STRIPES PREVIEW_KIB ZEROS3_CHUNK_CACHE_MIB AUTH PRIME_LONG HOLD ZEROS3_G1_RETIRE_ALL VERSIONS SIDE FOOTPRINT ZEROS3_PIPE_WORKERS GOMAXPROCS PROFILE RUN_KIB OBSERVE_WIN OBSERVE_LONG
export PERIOD_US=40000 ZEROS3_WINDOW_CACHE_MIB=0 ZEROS3_PIPE_STREAMS=10 NOTRACE=1 SAMPLE_RSS=1
export CASES='exe/5153/4/77 exe/0/10/67 exe/5153/4/77 exe/5153/4/77'
trial=${4:-CZ}
[[ $trial == CZ || $trial == DK || $trial == DM ]]
case "$3" in
 warm) order='CF CZ CZ CF';;
 flush) export FOOTPRINT=1;order='CZ CF CF CZ';;
 *) exit 2;;
esac
i=0
for arm in $order;do
 i=$((i+1))
 if ((i<=${SKIP_DONE:-0}));then continue;fi
 case "$arm" in CF) bin=$1;; CZ) bin=$2;;esac
 if [[ $arm == CZ ]];then arm=$trial;fi
 echo "arm=$arm HOLD=0 NOTRACE=1 AUTH=0 set=$3"
 [[ $("$bin" -test.list '^TestAstraLab$') == TestAstraLab ]]
 python3 "$(dirname "$0")/noise.py" "$bin" -test.run '^TestAstraLab$'
done
