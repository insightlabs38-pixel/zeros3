#!/bin/bash
# Paired comparison with DG. Signed ranges without prior whole-object
# admission. Also exercise concurrent history and sampled peaks.
set -euo pipefail
unset HISTORY2 AUTH PRIME_LONG HOLD NOTRACE VERSIONS SIDE SAMPLE_RSS FOOTPRINT ZEROS3_XD_PROG_CACHE_MIB GOMAXPROCS ZEROS3_WINDOW_CACHE_MIB PROFILE
export ZEROS3_G1_RETIRE_ALL=1 OBSERVE_WIN=1 OBSERVE_XD=1 PERIOD_US=8000 ZEROS3_WINDOW_CACHE_MIB=16
case "$3" in
 whole) export HOLD=1 ZEROS3_WINDOW_CACHE_MIB=24 CASES='exe/0/4/39 exe/4177/3/89 exe/0/2/25'; order='DJ DG DG DJ';;
 fresh) export HOLD=1 GOMAXPROCS=2 CASES='exe/1111/1/93 exe/3167/1/77 exe/5093/4/96'; order='DG DJ DJ DG';;
 sampled) export HOLD=1 SAMPLE_RSS=1 NOTRACE=1 FOOTPRINT=1 CASES='exe/1253/8/164 exe/4177/8/121'; order='DJ DG DG DJ';;
 held)
  scratch=$(mktemp -d "${TMPDIR:?}/pledge.XXXXXX")
  mkdir "$scratch/bin"
  ln -s "$(go env GOROOT)/pkg/tool/linux_amd64/vet" "$scratch/bin/go"
  export GOROOT=$scratch GOMAXPROCS=2 SIDE='tiny medium'
  export CASES='exe/1223/2/139 exe/3913/2/95 exe/56/3/599'
  order='DJ DG DG DJ';;
 *) exit 2;;
esac
for arm in $order;do
 case $arm in DG) bin=$1;; DJ) bin=$2;; esac
 echo "arm=$arm HOLD=${HOLD:-0} NOTRACE=${NOTRACE:-0} AUTH=0 set=$3"
 [[ $("$bin" -test.list '^TestAstraLab$') == TestAstraLab ]]
 python3 "$(dirname "$0")/noise.py" "$bin" -test.run '^TestAstraLab$'
done
