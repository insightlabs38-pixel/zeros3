#!/bin/bash
# Fresh processes with identical physical inputs. A repeats CF. Compare
# unprofiled cases separately, including a raw control with no static moves.
set -euo pipefail
unset BURSTS STRIPES PREVIEW_KIB ZEROS3_CHUNK_CACHE_MIB AUTH PRIME_LONG HOLD NOTRACE ZEROS3_G1_RETIRE_ALL VERSIONS SIDE SAMPLE_RSS FOOTPRINT ZEROS3_PIPE_STREAMS ZEROS3_PIPE_WORKERS GOMAXPROCS PROFILE RUN_KIB OBSERVE_WIN OBSERVE_LONG ZEROS3_PIPE_INFLIGHT_MIB ZEROS3_PIPE_MIN_MIB ZEROS3_PIPE_RUN_KIB
export PERIOD_US=40000 ZEROS3_WINDOW_CACHE_MIB=0
d=$(mktemp -d "${TMPDIR:?}/moves.XXXXXX")
case "$3" in
 solo) export CASES='exe/0/1/55 exe/5111/1/87 bulk/0/1/71'
   order='CF A EI A EI CF EI CF A EI A CF CF EI A A CF EI';;
 profile) export NOTRACE=1 CASES='exe/0/1/111';order='CF EI EI CF';;
 sampled) export SAMPLE_RSS=1 NOTRACE=1 FOOTPRINT=1 CASES='exe/0/1/37 exe/0/7/73';order='EI CF CF EI';;
 compiler) export HOLD=1 GOMAXPROCS=2 CASES='exe/0/1/37 exe/0/5/43 exe/4253/3/79';order='EI A CF CF A EI';;
 held)
   mkdir "$d/bin"
   ln -s "$(go env GOROOT)/pkg/tool/linux_amd64/link" "$d/bin/go"
   export GOROOT=$d GOMAXPROCS=2 CASES='exe/0/1/79 exe/0/4/83 exe/1543/3/101'
   order='A CF EI EI CF A';;
 *) exit 2;;
esac
i=0
for arm in $order;do
 i=$((i+1))
 if ((i<=${SKIP_DONE:-0}));then continue;fi
 bin=$1
 if [[ $arm == EI ]];then bin=$2;fi
 [[ $("$bin" -test.list '^TestAstraLab$') == TestAstraLab ]]
 echo "arm=$arm HOLD=${HOLD:-0} NOTRACE=${NOTRACE:-0} AUTH=0 set=$3"
 if [[ $3 == profile ]];then export PROFILE=$d/cpu$i;fi
 python3 "$(dirname "$0")/noise.py" "$bin" -test.run '^TestAstraLab$'
 if [[ $3 == profile ]];then
   go tool pprof -top -unit=ms -nodecount=22 -nodefraction=0 "$bin" "$PROFILE"
   echo "profiled=$i"
 fi
done
