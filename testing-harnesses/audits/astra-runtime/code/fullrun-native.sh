#!/bin/bash
# Four fresh processes per block. A repeats CF. Compare independent
# whole-only (EL) and interval (EJ) transfer under identical inputs.
set -euo pipefail
unset BURSTS STRIPES PREVIEW_KIB ZEROS3_CHUNK_CACHE_MIB AUTH PRIME_LONG HOLD NOTRACE ZEROS3_G1_RETIRE_ALL VERSIONS SIDE SAMPLE_RSS FOOTPRINT ZEROS3_PIPE_STREAMS ZEROS3_PIPE_WORKERS GOMAXPROCS PROFILE RUN_KIB OBSERVE_WIN OBSERVE_LONG ZEROS3_PIPE_INFLIGHT_MIB ZEROS3_PIPE_MIN_MIB ZEROS3_PIPE_RUN_KIB
export PERIOD_US=40000 ZEROS3_WINDOW_CACHE_MIB=0
d=$(mktemp -d "${TMPDIR:?}/fullrun.XXXXXX")
order='CF A EL EJ A EJ CF EL EJ EL A CF EL CF EJ A'
case "$4" in
 compiler) export HOLD=1 GOMAXPROCS=2 CASES='exe/0/5/33 exe/4253/3/47';;
 sampled) export HOLD=1 GOMAXPROCS=2 SAMPLE_RSS=1 NOTRACE=1 FOOTPRINT=1 CASES='exe/0/5/53 exe/4253/3/71'
   order='CF EJ EL EL EJ CF';;
 width) export CASES='exe/0/1/13 exe/0/7/51 exe/0/3/29';;
 held)
   mkdir "$d/bin"
   ln -s "$(go env GOROOT)/pkg/tool/linux_amd64/link" "$d/bin/go"
   export GOROOT=$d GOMAXPROCS=2 CASES='exe/0/4/83 exe/1543/3/101';;
 *) exit 2;;
esac
i=0
for arm in $order;do
 i=$((i+1))
 if ((i<=${SKIP_DONE:-0}));then continue;fi
 bin=$1
 if [[ $arm == EJ ]];then bin=$2;fi
 if [[ $arm == EL ]];then bin=$3;fi
 [[ $("$bin" -test.list '^TestAstraLab$') == TestAstraLab ]]
 echo "arm=$arm HOLD=${HOLD:-0} NOTRACE=${NOTRACE:-0} AUTH=0 set=$4"
 python3 "$(dirname "$0")/noise.py" "$bin" -test.run '^TestAstraLab$'
done
