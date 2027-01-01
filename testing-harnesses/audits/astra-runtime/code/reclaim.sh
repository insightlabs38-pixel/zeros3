#!/bin/bash
# Retired executable serving. Separate fresh stores with the same total
# configured ceiling for programs and windows. Upper uses BJ with a larger program cap.
set -euo pipefail
unset STRIPES PREVIEW_KIB ZEROS3_CHUNK_CACHE_MIB AUTH PRIME_LONG HOLD NOTRACE VERSIONS SIDE SAMPLE_RSS FOOTPRINT ZEROS3_PIPE_STREAMS ZEROS3_PIPE_WORKERS GOMAXPROCS PROFILE HISTORY2 RUN_KIB
export PERIOD_US=40000 ZEROS3_G1_RETIRE_ALL=1 OBSERVE_XD=1 OBSERVE_WIN=1 GOMAXPROCS=2
case "$4" in
 compiler)
  export HOLD=1 CASES='exe/0/1/3 exe/0/4/33 exe/4177/3/69 exe/0/1/19'
  order='EB EE Upper BJ BJ Upper EE EB';;
 held)
  d=$(mktemp -d "${TMPDIR:?}/allot.XXXXXX")
  mkdir "$d/bin"
  ln -s "$(go env GOROOT)/pkg/tool/linux_amd64/vet" "$d/bin/go"
  export GOROOT=$d CASES='exe/0/1/21 exe/1223/2/107 exe/3913/3/91 exe/56/3/311'
  order='EE BJ EB EB BJ EE';;
 sampled)
  export HOLD=1 SAMPLE_RSS=1 FOOTPRINT=1 NOTRACE=1 CASES='exe/0/4/33 exe/4177/8/99'
  order='Upper EE EB EB EE Upper';;
 default)
  export HOLD=1 CASES='exe/0/1/3 exe/0/4/33 exe/4177/3/69 exe/0/1/19'
  order='BJ EE A EB EB A EE BJ';;
 *) exit 2;;
esac
[[ $("$1" -test.list '^TestAstraLab$') == TestAstraLab ]]
i=0
for a in $order;do
 i=$((i+1))
 if ((i<=${SKIP_DONE:-0}));then continue;fi
 p=32
 if [[ $4 == default ]];then p=16;fi
 bin=$1
 case "$a" in Upper) p=33;; EB) bin=$2;; EE) bin=$3;; esac
 [[ $("$bin" -test.list '^TestAstraLab$') == TestAstraLab ]]
 export ZEROS3_XD_PROG_CACHE_MIB=$p ZEROS3_WINDOW_CACHE_MIB=$((48-p))
 echo "arm=$a HOLD=${HOLD:-0} NOTRACE=${NOTRACE:-0} AUTH=0 set=$4 program=$p window=$((48-p))"
 python3 "$(dirname "$0")/noise.py" "$bin" -test.run '^TestAstraLab$'
done
