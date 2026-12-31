#!/bin/bash
# Retired executable serving. Separate fresh stores with the same total
# configured ceiling for programs and windows. U repeats stock.
set -euo pipefail
unset STRIPES PREVIEW_KIB ZEROS3_CHUNK_CACHE_MIB AUTH PRIME_LONG HOLD NOTRACE VERSIONS SIDE SAMPLE_RSS FOOTPRINT ZEROS3_PIPE_STREAMS ZEROS3_PIPE_WORKERS GOMAXPROCS PROFILE HISTORY2 RUN_KIB
export PERIOD_US=40000 ZEROS3_G1_RETIRE_ALL=1 OBSERVE_XD=1 OBSERVE_WIN=1 GOMAXPROCS=2
case "$2" in
 compiler)
  export HOLD=1 CASES='exe/0/1/3 exe/0/4/33 exe/4177/3/69 exe/0/1/19'
  order='P32 U P33 P31 P16 P16 P31 P33 U P32';;
 held)
  d=$(mktemp -d "${TMPDIR:?}/allot.XXXXXX")
  mkdir "$d/bin"
  ln -s "$(go env GOROOT)/pkg/tool/linux_amd64/vet" "$d/bin/go"
  export GOROOT=$d CASES='exe/0/1/21 exe/1223/2/107 exe/3913/3/91 exe/56/3/311'
  order='P33 P16 P32 P32 P16 P33';;
 sampled)
  export HOLD=1 SAMPLE_RSS=1 FOOTPRINT=1 NOTRACE=1 CASES='exe/0/4/33 exe/4177/8/99'
  order='P16 P32 P33 P33 P32 P16';;
 *) exit 2;;
esac
[[ $("$1" -test.list '^TestAstraLab$') == TestAstraLab ]]
i=0
for a in $order;do
 i=$((i+1))
 if ((i<=${SKIP_DONE:-0}));then continue;fi
 case $a in U) p=16;; P*) p=${a#P};;esac
 export ZEROS3_XD_PROG_CACHE_MIB=$p ZEROS3_WINDOW_CACHE_MIB=$((48-p))
 echo "arm=$a HOLD=${HOLD:-0} NOTRACE=${NOTRACE:-0} AUTH=0 set=$2 program=$p window=$((48-p))"
 python3 "$(dirname "$0")/noise.py" "$1" -test.run '^TestAstraLab$'
done
