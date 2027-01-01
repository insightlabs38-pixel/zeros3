#!/bin/bash
# Fresh native processes for both duplicates. No extra policy loads or
# per-record diagnostic counters. A is CF and B is EN. Balance position
# and predecessor within each four-row Williams square.
set -euo pipefail
unset LAG_START PAIRED STRIPES PREVIEW_KIB AUTH PRIME_LONG HOLD NOTRACE ZEROS3_G1_RETIRE_ALL VERSIONS SIDE SAMPLE_RSS FOOTPRINT ZEROS3_PIPE_STREAMS ZEROS3_PIPE_WORKERS GOMAXPROCS PROFILE RUN_KIB OBSERVE_WIN OBSERVE_LONG ASTRA_MATCH BURSTS ZEROS3_PIPE_RUN_KIB ZEROS3_PIPE_INFLIGHT_MIB ZEROS3_PIPE_MIN_MIB
export PERIOD_US=40000 ZEROS3_CHUNK_CACHE_MIB=0 ZEROS3_WINDOW_CACHE_MIB=0 GOMAXPROCS=2
order='CF EN A B EN B CF A B A EN CF A CF B EN'
case "$3" in
 compiler) export HOLD=1 CASES='exe/0/5/33 exe/4253/3/47';;
 clean) export HOLD=1 NOTRACE=1 CASES='exe/0/5/33 exe/0/2/26'
   order='A CF B EN B A EN CF EN B CF A CF EN A B';;
 sampled) export HOLD=1 SAMPLE_RSS=1 FOOTPRINT=1 NOTRACE=1 CASES='exe/0/5/53 exe/0/7/55'
   order='EN CF CF EN';;
 held)
   scratch=$(mktemp -d "${TMPDIR:?}/lag.XXXXXX")
   mkdir "$scratch/bin"
   ln -s "$(go env GOROOT)/pkg/tool/linux_amd64/link" "$scratch/bin/go"
   export GOROOT=$scratch CASES='exe/0/4/83 exe/1543/3/101'
   order='CF EN EN CF';;
 width)
   unset GOMAXPROCS
   export CASES='exe/0/1/13 exe/0/7/51'
   order='EN CF CF EN';;
 *) exit 2;;
esac
i=0
for arm in $order;do
 i=$((i+1))
 if ((i<=${SKIP_DONE:-0}));then continue;fi
 bin=$1
 if [[ $arm == EN || $arm == B ]];then bin=$2;fi
 [[ $("$bin" -test.list '^TestAstraLab$') == TestAstraLab ]]
 echo "arm=$arm HOLD=${HOLD:-0} NOTRACE=${NOTRACE:-0} AUTH=0 set=$3"
 python3 "$(dirname "$0")/noise.py" "$bin" -test.run '^TestAstraLab$'
done
