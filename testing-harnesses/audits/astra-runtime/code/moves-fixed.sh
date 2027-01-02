#!/bin/bash
# Same native binaries. Remove schedule-dependent work sharing by keeping
# all objects below the stream threshold. Require equal run and wire work.
set -euo pipefail
unset BURSTS STRIPES PREVIEW_KIB AUTH PRIME_LONG HOLD NOTRACE ZEROS3_G1_RETIRE_ALL VERSIONS SIDE SAMPLE_RSS FOOTPRINT ZEROS3_PIPE_STREAMS ZEROS3_PIPE_WORKERS GOMAXPROCS PROFILE RUN_KIB OBSERVE_WIN OBSERVE_LONG ZEROS3_PIPE_INFLIGHT_MIB ZEROS3_PIPE_RUN_KIB
export ZEROS3_PIPE_MIN_MIB=64 ZEROS3_WINDOW_CACHE_MIB=0 ZEROS3_CHUNK_CACHE_MIB=0 PERIOD_US=40000 GOMAXPROCS=2
case "$3" in
 compiler)
   export HOLD=1 CASES='exe/0/5/29 exe/4253/3/57 bulk/0/4/45'
   order='CF EI A B EI B CF A B A EI CF A CF B EI';;
 held)
   d=$(mktemp -d "${TMPDIR:?}/fixed.XXXXXX")
   mkdir "$d/bin"
   ln -s "$(go env GOROOT)/pkg/tool/linux_amd64/link" "$d/bin/go"
   export GOROOT=$d CASES='exe/0/4/73 exe/1543/3/101 bulk/0/4/45'
   order='A CF B EI B A EI CF EI B CF A CF EI A B';;
 *) exit 2;;
esac
i=0
for arm in $order;do
 i=$((i+1))
 if ((i<=${SKIP_DONE:-0}));then continue;fi
 bin=$1
 if [[ $arm == EI || $arm == B ]];then bin=$2;fi
 [[ $("$bin" -test.list '^TestAstraLab$') == TestAstraLab ]]
 echo "arm=$arm HOLD=${HOLD:-0} NOTRACE=0 AUTH=0 set=$3"
 python3 "$(dirname "$0")/noise.py" "$bin" -test.run '^TestAstraLab$'
done
