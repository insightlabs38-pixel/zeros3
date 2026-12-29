#!/bin/bash
# Signed, interleaved within a store. No changes to real cache age.
set -euo pipefail
unset HISTORY2 AUTH PRIME_LONG HOLD NOTRACE VERSIONS SIDE SAMPLE_RSS FOOTPRINT ZEROS3_XD_PROG_CACHE_MIB GOMAXPROCS ZEROS3_WINDOW_CACHE_MIB PROFILE
export ZEROS3_G1_RETIRE_ALL=1 OBSERVE_WIN=1 OBSERVE_XD=1 PERIOD_US=8000
case "$2" in
 fresh) export HOLD=1 GOMAXPROCS=2 ZEROS3_WINDOW_CACHE_MIB=16 CASES='exe/3167/1/33 exe/5093/4/51';;
 transition) export HOLD=1 GOMAXPROCS=2 ZEROS3_WINDOW_CACHE_MIB=24 CASES="exe/4177/3/29 exe/0/1/11";;
 partial) export HOLD=1 ZEROS3_WINDOW_CACHE_MIB=16 SIDE='tiny medium' CASES='exe/1111/3/81 exe/4177/3/47';;
 held)
  scratch=$(mktemp -d "${TMPDIR:?}/restart.XXXXXX")
  mkdir "$scratch/bin"
  ln -s "$(go env GOROOT)/pkg/tool/linux_amd64/vet" "$scratch/bin/go"
  export GOROOT=$scratch ZEROS3_WINDOW_CACHE_MIB=16 GOMAXPROCS=2 SIDE='tiny medium'
  export CASES='exe/1223/2/86 exe/3913/2/59';;
 *) exit 2;;
esac
echo "diagnostic=$2"
[[ $("$1" -test.list '^TestAstraLab$') == TestAstraLab ]]
python3 "$(dirname "$0")/noise.py" "$1" -test.run '^TestAstraLab$'
