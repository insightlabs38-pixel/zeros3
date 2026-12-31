#!/bin/bash
# Equal budgets in each group. A repeats CF. Space is charged to the
# clock in EA, the window in DX. Compare occupancy as well as requests.
set -euo pipefail
unset STRIPES PREVIEW_KIB ZEROS3_CHUNK_CACHE_MIB AUTH PRIME_LONG HOLD NOTRACE ZEROS3_G1_RETIRE_ALL VERSIONS SIDE SAMPLE_RSS FOOTPRINT ZEROS3_WINDOW_CACHE_MIB ZEROS3_PIPE_STREAMS ZEROS3_PIPE_WORKERS GOMAXPROCS PROFILE RUN_KIB OBSERVE_WIN OBSERVE_LONG ASTRA_MATCH BURSTS ZEROS3_PIPE_RUN_KIB ZEROS3_PIPE_INFLIGHT_MIB ZEROS3_PIPE_MIN_MIB
export PERIOD_US=40000 OBSERVE_WIN=1

case "$4" in
 split)
  export ZEROS3_WINDOW_CACHE_MIB=16 ZEROS3_CHUNK_CACHE_MIB=16 CASES="exe/0/1/1 exe/0/1/1 exe/0/1/19 exe/0/6/41 exe/5609/3/47 bulk/0/4/23"
  order="DX A EA CF CF EA A DX";;
 resident)
  # Isolate the effect on a small pre-warmed working set and a source
  # read unrelated to the repeated large scan. Disable the outer window.
  export ZEROS3_WINDOW_CACHE_MIB=0 ZEROS3_CHUNK_CACHE_MIB=8 CASES="medium/0/1/9 medium/0/2/99 exe/0/5/41 medium/0/2/99 exe/649/4/73 bulk/0/4/23"
  order="EA CF A A CF EA";;
 held)
  export HOLD=1 GOMAXPROCS=2 ZEROS3_WINDOW_CACHE_MIB=24 ZEROS3_CHUNK_CACHE_MIB=24 CASES="exe/0/1/13 exe/0/4/29 exe/5813/3/47 exe/891/4/71"
  order="CF DX EA EA DX CF";;
 sampled)
  export NOTRACE=1 FOOTPRINT=1 SAMPLE_RSS=1 CASES="exe/0/9/53 exe/0/1/23"
  order="EA DX CF CF DX EA";;
 *) exit 2;;
esac
i=0
for arm in $order;do
 i=$((i+1))
 if ((i<=${SKIP_DONE:-0}));then continue;fi
 case "$arm" in CF|A) bin=$1;; DX) bin=$2;; EA) bin=$3;; esac
 [[ $("$bin" -test.list '^TestAstraLab$') == TestAstraLab ]]
 echo "arm=$arm HOLD=${HOLD:-0} NOTRACE=${NOTRACE:-0} AUTH=${AUTH:-0} set=$4"
 python3 "$(dirname "$0")/noise.py" "$bin" -test.run '^TestAstraLab$'
done
