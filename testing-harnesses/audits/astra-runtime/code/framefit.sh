#!/bin/bash
# End long output at a useful earlier frame when rounding up overflows
# the largest reusable class. Include fresh, held and inactive controls.
set -euo pipefail
unset HISTORY2 AUTH PRIME_LONG HOLD NOTRACE VERSIONS SIDE SAMPLE_RSS FOOTPRINT PROFILE ZEROS3_XD_PROG_CACHE_MIB GOMAXPROCS ZEROS3_WINDOW_CACHE_MIB
export ZEROS3_G1_RETIRE_ALL=1 OBSERVE_WIN=1 OBSERVE_XD=1 PERIOD_US=8000
case "$3" in
 compiler) export HOLD=1 GOMAXPROCS=2 ZEROS3_WINDOW_CACHE_MIB=24 CASES='exe/4177/3/39 exe/0/1/27 exe/0/4/48'; order='BJ DH DH BJ';;
 fresh) export HOLD=1 SIDE='tiny medium' ZEROS3_WINDOW_CACHE_MIB=16 CASES='exe/0/4/47 exe/9073/3/67'; order='DH BJ BJ DH';;
 sampled) export HOLD=1 SAMPLE_RSS=1 NOTRACE=1 FOOTPRINT=1 ZEROS3_WINDOW_CACHE_MIB=16 CASES='exe/0/4/48 exe/0/8/57'; order='DH BJ BJ DH';;
 disabled) export HOLD=1 ZEROS3_WINDOW_CACHE_MIB=0 CASES='exe/0/2/33'; order='BJ DH DH BJ';;
 ordinary) unset ZEROS3_G1_RETIRE_ALL; export CASES='bulk/0/4/81 medium/0/2/311'; order='BJ DH DH BJ';;
 held)
  scratch=$(mktemp -d "${TMPDIR:?}/restart.XXXXXX")
  mkdir "$scratch/bin"
  ln -s "$(go env GOROOT)/pkg/tool/linux_amd64/vet" "$scratch/bin/go"
  export GOROOT=$scratch ZEROS3_WINDOW_CACHE_MIB=16 GOMAXPROCS=2 SIDE='tiny medium'
  export CASES='exe/0/2/47 exe/6391/2/69'
  order='DH BJ BJ DH';;
 *) exit 2;;
esac
for arm in $order;do
 case $arm in BJ) bin=$1;; DH) bin=$2;;esac
 echo "arm=$arm HOLD=${HOLD:-0} NOTRACE=${NOTRACE:-0} AUTH=0 set=$3"
 [[ $("$bin" -test.list '^TestAstraLab$') == TestAstraLab ]]
 python3 "$(dirname "$0")/noise.py" "$bin" -test.run '^TestAstraLab$'
done
