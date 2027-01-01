#!/bin/bash
# Retired executable reads. Compare against both the existing windows and
# demand-only loans. A reruns the unmodified BJ binary in a fresh process.
set -euo pipefail
unset HISTORY2 AUTH PRIME_LONG HOLD NOTRACE VERSIONS SIDE SAMPLE_RSS FOOTPRINT ZEROS3_XD_PROG_CACHE_MIB PROFILE ZEROS3_CHUNK_CACHE_MIB STRIPES PREVIEW_KIB
export GOMAXPROCS=2 ZEROS3_G1_RETIRE_ALL=1 OBSERVE_WIN=1 OBSERVE_XD=1 ZEROS3_WINDOW_CACHE_MIB=24 PERIOD_US=8000
case "$4" in
 compiler)
   export HOLD=1 CASES='exe/0/1/7 exe/0/1/27 exe/4177/3/91 exe/0/4/33'
   order='EH DY A BJ BJ A DY EH';;
 sampled)
   export HOLD=1 NOTRACE=1 SAMPLE_RSS=1 FOOTPRINT=1 CASES='exe/0/1/9 exe/0/4/33 exe/4177/8/99'
   order='DY BJ EH EH BJ DY';;
 fresh)
   export HOLD=1 ZEROS3_WINDOW_CACHE_MIB=16 CASES='exe/1111/1/93 exe/3167/1/93 exe/5093/4/128'
   order='A EH BJ BJ EH A';;
 held)
   dir=$(mktemp -d "${TMPDIR:?}/loans.XXXXXX")
   mkdir "$dir/bin"
   ln -s "$(go env GOROOT)/pkg/tool/linux_amd64/vet" "$dir/bin/go"
   export GOROOT=$dir ZEROS3_WINDOW_CACHE_MIB=16 CASES='exe/0/1/9 exe/0/1/27 exe/3913/2/95 exe/56/3/599'
   order='BJ A EH DY DY EH A BJ';;
 *) exit 2;;
esac
i=0
for arm in $order;do
 i=$((i+1))
 if ((i<=${SKIP_DONE:-0}));then continue;fi
 case "$arm" in BJ|A) bin=$1;;DY) bin=$2;;EH) bin=$3;;esac
 [[ $("$bin" -test.list '^TestAstraLab$') == TestAstraLab ]]
 echo "arm=$arm HOLD=${HOLD:-0} NOTRACE=${NOTRACE:-0} AUTH=0 set=$4"
 python3 "$(dirname "$0")/noise.py" "$bin" -test.run '^TestAstraLab$'
done
