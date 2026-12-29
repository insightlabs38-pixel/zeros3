#!/bin/bash
# BJ and DB. Exercise resident suppression after whole reuse, and fresh ranges
# without a prior whole. Include inactive short requests and disabled window cache.
set -euo pipefail
unset HISTORY2 AUTH PRIME_LONG HOLD NOTRACE VERSIONS SIDE SAMPLE_RSS FOOTPRINT ZEROS3_XD_PROG_CACHE_MIB GOMAXPROCS ZEROS3_WINDOW_CACHE_MIB PROFILE
export ZEROS3_G1_RETIRE_ALL=1 OBSERVE_WIN=1 OBSERVE_XD=1 PERIOD_US=8000
case "$3" in
 compiler) export HOLD=1 GOMAXPROCS=2 ZEROS3_WINDOW_CACHE_MIB=24 CASES='exe/0/2/33 exe/4177/3/132 exe/0/1/23'; order='BJ DB DB BJ';;
 fresh) export HOLD=1 SIDE='tiny medium' ZEROS3_WINDOW_CACHE_MIB=16 CASES='exe/3167/1/93 exe/5093/4/128'; order='DB BJ BJ DB';;
 sampled) export HOLD=1 SAMPLE_RSS=1 NOTRACE=1 FOOTPRINT=1 ZEROS3_WINDOW_CACHE_MIB=24 CASES='exe/4177/8/121'; order='DB BJ BJ DB';;
 disabled) export HOLD=1 ZEROS3_WINDOW_CACHE_MIB=0 CASES='exe/4177/3/76'; order='BJ DB DB BJ';;
 held)
  scratch=$(mktemp -d "${TMPDIR:?}/resident.XXXXXX")
  mkdir "$scratch/bin"
  ln -s "$(go env GOROOT)/pkg/tool/linux_amd64/vet" "$scratch/bin/go"
  export GOROOT=$scratch ZEROS3_WINDOW_CACHE_MIB=16 GOMAXPROCS=2 SIDE='tiny medium'
  export CASES='exe/0/1/33 exe/3913/2/246 exe/56/3/1312'
  order='DB BJ BJ DB';;
 *) exit 2;;
esac
for arm in $order;do
 case $arm in BJ) bin=$1;; DB) bin=$2;;esac
 echo "arm=$arm HOLD=${HOLD:-0} NOTRACE=${NOTRACE:-0} AUTH=0 set=$3"
 [[ $("$bin" -test.list '^TestAstraLab$') == TestAstraLab ]]
 python3 "$(dirname "$0")/noise.py" "$bin" -test.run '^TestAstraLab$'
done
