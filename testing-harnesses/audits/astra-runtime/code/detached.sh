#!/bin/bash
# Pair the same cache change with and without replay. A repeats the
# control. Lock profiles include setup and are separate from timing.
set -euo pipefail
unset STRIPES PREVIEW_KIB ZEROS3_CHUNK_CACHE_MIB AUTH PRIME_LONG HOLD NOTRACE ZEROS3_G1_RETIRE_ALL VERSIONS SIDE SAMPLE_RSS FOOTPRINT ZEROS3_WINDOW_CACHE_MIB ZEROS3_PIPE_STREAMS ZEROS3_PIPE_WORKERS GOMAXPROCS PROFILE RUN_KIB OBSERVE_WIN OBSERVE_LONG ASTRA_MATCH BURSTS ZEROS3_PIPE_RUN_KIB ZEROS3_PIPE_INFLIGHT_MIB ZEROS3_PIPE_MIN_MIB
export PERIOD_US=40000 OBSERVE_WIN=1
case "$3" in
 windows)
    base=CF;trial=EG
    export AUTH=1 CASES='hist4/0/1/7 hist4/3611/7/89 hist3/509/4/167 hist4/0/4/73 bulk/0/3/27'
    order='EG A CF CF A EG';;
 shapes)
    base=CW;trial=EGH
    export CASES='exe/0/1/4 exe/0/1/27 exe/0/9/89 exe/4537/4/97'
    order='CW A EGH EGH A CW';;
 held)
    base=CW;trial=EGH
    dir=$(mktemp -d "${TMPDIR:?}/warmed.XXXXXX")
    mkdir "$dir/bin"
    ln -s "$(go env GOROOT)/pkg/tool/linux_amd64/link" "$dir/bin/go"
    export GOROOT=$dir GOMAXPROCS=2 ZEROS3_WINDOW_CACHE_MIB=12 CASES='exe/0/1/9 exe/4253/3/97 exe/1543/3/127'
    order='A EGH CW CW EGH A';;
 sampled)
    base=CW;trial=EGH
    export SAMPLE_RSS=1 FOOTPRINT=1 NOTRACE=1 CASES='exe/0/1/9 exe/0/9/73'
    order='EGH CW CW EGH';;
 profile)
    base=CW;trial=EGH
    dir=$(mktemp -d "${TMPDIR:?}/locks.XXXXXX")
    export NOTRACE=1 CASES='exe/0/1/4 exe/0/9/127'
    order='CW EGH EGH CW';;
 *) exit 2;;
esac
i=0
for arm in $order;do
 i=$((i+1))
 if ((i<=${SKIP_DONE:-0}));then continue;fi
 if [[ $arm == "$base" || $arm == A ]];then bin=$1;else [[ $arm == "$trial" ]];bin=$2;fi
 [[ $("$bin" -test.list '^TestAstraLab$') == TestAstraLab ]]
 echo "arm=$arm HOLD=0 NOTRACE=${NOTRACE:-0} AUTH=${AUTH:-0} set=$3"
 flags=()
 if [[ $3 == profile ]];then flags=(-test.mutexprofile="$dir/locks$i" -test.mutexprofilefraction=1);fi
 python3 "$(dirname "$0")/noise.py" "$bin" -test.run '^TestAstraLab$' "${flags[@]}"
 if [[ $3 == profile ]];then
   for metric in delay contentions;do
     go tool pprof -top -cum -nodecount=30 -nodefraction=0 -sample_index="$metric" -show='zeros3\.' "$bin" "$dir/locks$i"
   done
   echo "profiled=$i"
 fi
done
