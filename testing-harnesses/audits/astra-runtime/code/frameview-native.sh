#!/bin/bash
# Native BJ and a separate duplicate A. EO advertises active programs.
# EQ can also use them as output. Compare on the same retired objects.
set -euo pipefail
unset STRIPES PREVIEW_KIB ZEROS3_CHUNK_CACHE_MIB AUTH PRIME_LONG HOLD NOTRACE VERSIONS SIDE SAMPLE_RSS FOOTPRINT ZEROS3_PIPE_STREAMS ZEROS3_PIPE_WORKERS GOMAXPROCS PROFILE HISTORY2 RUN_KIB ZEROS3_XD_PROG_CACHE_MIB
export PERIOD_US=8000 ZEROS3_G1_RETIRE_ALL=1 OBSERVE_XD=1 OBSERVE_WIN=1 GOMAXPROCS=2 ZEROS3_WINDOW_CACHE_MIB=24
case "$4" in
 cold)
  export HOLD=1 CASES='exe/4177/8/73 exe/4847/5/89'
  order='BJ EO A EQ EO EQ BJ A EQ A EO BJ A BJ EQ EO';;
 warm)
  export HOLD=1 CASES='exe/0/1/7 exe/4177/3/61 exe/0/1/19'
  order='A BJ EO EQ EQ EO BJ A';;
 held)
  dir=$(mktemp -d "${TMPDIR:?}/fv.XXXXXX")
  mkdir "$dir/bin"
  ln -s "$(go env GOROOT)/pkg/tool/linux_amd64/vet" "$dir/bin/go"
  export GOROOT=$dir ZEROS3_WINDOW_CACHE_MIB=16 CASES='exe/1223/2/77 exe/3913/2/67 exe/56/3/311 exe/0/1/23'
  order='EO EQ BJ BJ EQ EO';;
 sampled)
  export HOLD=1 NOTRACE=1 SAMPLE_RSS=1 FOOTPRINT=1 CASES='exe/4177/8/91 exe/0/1/23'
  order='EQ BJ EO EO BJ EQ';;
 *) exit 2;;
esac
i=0
for arm in $order;do
 i=$((i+1))
 if ((i<=${SKIP_DONE:-0}));then continue;fi
 bin=$1
 if [[ $arm == EO ]];then bin=$2;fi
 if [[ $arm == EQ ]];then bin=$3;fi
 [[ $("$bin" -test.list '^TestAstraLab$') == TestAstraLab ]]
 echo "arm=$arm HOLD=${HOLD:-0} NOTRACE=${NOTRACE:-0} AUTH=0 set=$4 window=$ZEROS3_WINDOW_CACHE_MIB"
 python3 "$(dirname "$0")/noise.py" "$bin" -test.run '^TestAstraLab$'
done
