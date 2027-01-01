#!/bin/bash
# Native disjoint-group trial. A is CF. All ordinary runs use the
# unchanged signed rotating offsets, with a held fixture and scrub.
set -euo pipefail
unset STRIPES PREVIEW_KIB AUTH PRIME_LONG HOLD NOTRACE ZEROS3_G1_RETIRE_ALL VERSIONS SIDE SAMPLE_RSS FOOTPRINT ZEROS3_PIPE_STREAMS ZEROS3_PIPE_WORKERS GOMAXPROCS PROFILE RUN_KIB OBSERVE_WIN OBSERVE_LONG ASTRA_MATCH BURSTS ZEROS3_PIPE_RUN_KIB ZEROS3_PIPE_INFLIGHT_MIB ZEROS3_PIPE_MIN_MIB
export PERIOD_US=40000 ZEROS3_CHUNK_CACHE_MIB=0 ZEROS3_WINDOW_CACHE_MIB=0 GOMAXPROCS=2
order='CF EM A EM A CF A CF EM A EM CF CF A EM EM CF A'
case "$3" in
 compiler) export HOLD=1 CASES='exe/4253/3/47 exe/4979/7/63';;
 sampled) export HOLD=1 SAMPLE_RSS=1 FOOTPRINT=1 NOTRACE=1 CASES='exe/4253/3/47 exe/4979/7/63'
  order='CF EM EM CF';;
 held)
  scratch=$(mktemp -d "${TMPDIR:?}/cohort.XXXXXX")
  mkdir "$scratch/bin"
  ln -s "$(go env GOROOT)/pkg/tool/linux_amd64/link" "$scratch/bin/go"
  export GOROOT=$scratch CASES='exe/4429/4/103 exe/5173/6/83+scrub'
  order='CF A EM EM A CF';;
 sparse)
  export HOLD=1 STRIPES=1 CASES='exe/4251/5/45 exe/5255/4/53'
  order='EM CF CF EM';;
 *) exit 2;;
esac
i=0
for arm in $order;do
 i=$((i+1))
 if ((i<=${SKIP_DONE:-0}));then continue;fi
 bin=$1
 if [[ $arm == EM ]];then bin=$2;fi
 [[ $("$bin" -test.list '^TestAstraLab$') == TestAstraLab ]]
 echo "arm=$arm HOLD=${HOLD:-0} NOTRACE=${NOTRACE:-0} AUTH=0 set=$3"
 python3 "$(dirname "$0")/noise.py" "$bin" -test.run '^TestAstraLab$'
done
