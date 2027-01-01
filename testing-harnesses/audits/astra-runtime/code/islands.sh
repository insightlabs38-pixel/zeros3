#!/bin/bash
# Revisit the same whole scan after small requests perturb the clock.
# The A arm repeats EA, including identical cache allocation and ordering.
set -euo pipefail
unset STRIPES PREVIEW_KIB ZEROS3_CHUNK_CACHE_MIB AUTH PRIME_LONG HOLD NOTRACE ZEROS3_G1_RETIRE_ALL VERSIONS SIDE SAMPLE_RSS FOOTPRINT ZEROS3_WINDOW_CACHE_MIB ZEROS3_PIPE_STREAMS ZEROS3_PIPE_WORKERS GOMAXPROCS PROFILE RUN_KIB OBSERVE_WIN OBSERVE_LONG ASTRA_MATCH BURSTS ZEROS3_PIPE_RUN_KIB ZEROS3_PIPE_INFLIGHT_MIB ZEROS3_PIPE_MIN_MIB
export PERIOD_US=40000 OBSERVE_WIN=1
case ${5:-ED} in ED|EK) candidate=${5:-ED} ;; *) exit 2;; esac
case "$4" in
 churn)
  export ZEROS3_WINDOW_CACHE_MIB=0 ZEROS3_CHUNK_CACHE_MIB=16
  export CASES='medium/0/1/9 exe/0/1/4 exe/649/4/73 exe/0/1/19 exe/0/6/41 medium/0/2/99 bulk/0/4/23'
  order='ED CF A EA EA A CF ED';;
 held)
  export HOLD=1 GOMAXPROCS=2 ZEROS3_WINDOW_CACHE_MIB=24 ZEROS3_CHUNK_CACHE_MIB=24
  export CASES='exe/0/1/5 exe/891/4/71 exe/5813/3/47 exe/0/4/29'
  order='EA ED CF CF ED EA';;
 sampled)
  export SAMPLE_RSS=1 FOOTPRINT=1 NOTRACE=1 ZEROS3_WINDOW_CACHE_MIB=0 ZEROS3_CHUNK_CACHE_MIB=16
  export CASES='exe/0/1/4 exe/649/4/73 exe/0/9/49'
  order='CF ED EA EA ED CF';;
 revisit)
  export ZEROS3_WINDOW_CACHE_MIB=0 ZEROS3_CHUNK_CACHE_MIB=12
  export CASES='exe/0/1/1 exe/0/1/1 exe/0/6/29 exe/649/3/63 exe/0/6/29'
  order='CF A ED EA A EA CF ED EA ED A CF ED CF EA A';;
 *) exit 2;;
esac
order=${order//ED/$candidate}
i=0
for arm in $order;do
 i=$((i+1))
 if ((i<=${SKIP_DONE:-0}));then continue;fi
 case "$arm" in CF) bin=$1;; EA|A) bin=$2;; ED|EK) bin=$3;; esac
 [[ $("$bin" -test.list '^TestAstraLab$') == TestAstraLab ]]
 echo "arm=$arm HOLD=${HOLD:-0} NOTRACE=${NOTRACE:-0} AUTH=0 set=$4"
 python3 "$(dirname "$0")/noise.py" "$bin" -test.run '^TestAstraLab$'
done
