#!/bin/bash
# Interleave whole, unaligned and unrelated reads across independently
# built CF, CW, DW and DX. A repeats CF. Counts of secondary requests
# depend on foreground duration. Use the matched trials for fixed work.
set -euo pipefail
unset STRIPES PREVIEW_KIB ZEROS3_CHUNK_CACHE_MIB AUTH PRIME_LONG HOLD NOTRACE ZEROS3_G1_RETIRE_ALL VERSIONS SIDE SAMPLE_RSS FOOTPRINT ZEROS3_WINDOW_CACHE_MIB ZEROS3_PIPE_STREAMS ZEROS3_PIPE_WORKERS GOMAXPROCS PROFILE RUN_KIB OBSERVE_WIN OBSERVE_LONG ASTRA_MATCH BURSTS ZEROS3_PIPE_RUN_KIB ZEROS3_PIPE_INFLIGHT_MIB ZEROS3_PIPE_MIN_MIB
export PERIOD_US=40000 OBSERVE_WIN=1
case "$5" in
 pressure)
  export ZEROS3_WINDOW_CACHE_MIB=8 AUTH=1 SIDE='long-hist4 tiny' CASES='exe/0/1/39 exe/0/4/43+scrub bulk/0/4/39'
  order='CW A DX DW CF CF DW DX A CW';;
 shapes)
  export CASES='exe/0/1/1 exe/0/1/1 exe/0/1/33 exe/0/9/59 exe/4537/4/71'
  order='DX DW CF CW CW CF DW DX';;
 held)
  temp=$(mktemp -d "${TMPDIR:?}/fronts.XXXXXX")
  mkdir "$temp/bin"
  ln -s "$(go env GOROOT)/pkg/tool/linux_amd64/link" "$temp/bin/go"
  export GOROOT=$temp GOMAXPROCS=2 ZEROS3_WINDOW_CACHE_MIB=12 CASES='exe/0/1/45 exe/0/5/57 exe/4253/3/97 exe/1543/3/113'
  order='DW CF CW A DX DX A CW CF DW';;
 sampled)
  export NOTRACE=1 FOOTPRINT=1 SAMPLE_RSS=1 CASES='exe/0/9/59 exe/0/1/23'
  order='CF DX CW DW DW CW DX CF';;
 *) exit 2;;
esac
i=0
for arm in $order;do
 i=$((i+1))
 if ((i<=${SKIP_DONE:-0}));then continue;fi
 case "$arm" in CF|A) bin=$1;; CW) bin=$2;; DW) bin=$3;; DX) bin=$4;; esac
 [[ $("$bin" -test.list '^TestAstraLab$') == TestAstraLab ]]
 echo "arm=$arm HOLD=${HOLD:-0} NOTRACE=${NOTRACE:-0} AUTH=${AUTH:-0} set=$5"
 python3 "$(dirname "$0")/noise.py" "$bin" -test.run '^TestAstraLab$'
done
