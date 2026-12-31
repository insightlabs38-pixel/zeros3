#!/bin/bash
# Independent native binaries. A repeats CF. CP allows only concurrent
# continuation. CW also retains verified progress. DD adds backpressure.
# Distinguish active side work at fixed arrival rates from equal-count
# comparisons in replay-turns and hot-turns.
set -euo pipefail
unset STRIPES PREVIEW_KIB ZEROS3_CHUNK_CACHE_MIB AUTH PRIME_LONG HOLD NOTRACE ZEROS3_G1_RETIRE_ALL VERSIONS SIDE SAMPLE_RSS FOOTPRINT ZEROS3_WINDOW_CACHE_MIB ZEROS3_PIPE_STREAMS ZEROS3_PIPE_WORKERS GOMAXPROCS PROFILE RUN_KIB OBSERVE_LONG ASTRA_MATCH BURSTS ZEROS3_PIPE_RUN_KIB ZEROS3_PIPE_INFLIGHT_MIB ZEROS3_PIPE_MIN_MIB
export PERIOD_US=40000 OBSERVE_WIN=1
case "$5" in
 mixed)
   export AUTH=1 SIDE='long-hist4 tiny' CASES='exe/0/9/55 exe/0/9/55 exe/4537/4/89'
   order='CW CP A DD CF CF DD A CP CW';;
 compiler)
   export GOMAXPROCS=2 ZEROS3_WINDOW_CACHE_MIB=24 HOLD=1 CASES='exe/0/1/1 exe/0/1/1 exe/0/1/25 exe/0/3/33'
   order='CF CW CP DD DD CP CW CF';;
 sampled)
   export NOTRACE=1 FOOTPRINT=1 SAMPLE_RSS=1 CASES='exe/0/9/71 exe/0/1/23'
   order='DD CF CP CW CW CP CF DD';;
 churn)
   export AUTH=1 SIDE='long-hist4 tiny' ZEROS3_WINDOW_CACHE_MIB=8 CASES='exe/0/1/27 exe/0/4/47+scrub bulk/0/4/49'
   order='CP CF CW DD DD CW CF CP';;
 held)
   dir=$(mktemp -d "${TMPDIR:?}/seq.XXXXXX")
   mkdir "$dir/bin"
   ln -s "$(go env GOROOT)/pkg/tool/linux_amd64/link" "$dir/bin/go"
   export GOROOT=$dir ZEROS3_WINDOW_CACHE_MIB=12 GOMAXPROCS=2 CASES='exe/0/1/37 exe/0/5/73 exe/4253/3/97 exe/1543/3/123'
   order='DD A CW CF CP CP CF CW A DD';;
 *) exit 2;;
esac
i=0
for arm in $order;do
 i=$((i+1))
 if ((i<=${SKIP_DONE:-0}));then continue;fi
 case "$arm" in CF|A) bin=$1;; CP) bin=$2;; CW) bin=$3;; DD) bin=$4;; esac
 [[ $("$bin" -test.list '^TestAstraLab$') == TestAstraLab ]]
 echo "arm=$arm HOLD=${HOLD:-0} NOTRACE=${NOTRACE:-0} AUTH=${AUTH:-0} set=$5"
 python3 "$(dirname "$0")/noise.py" "$bin" -test.run '^TestAstraLab$'
done
