#!/bin/bash
# Start each three-range sequence with empty window, program and
# chunk caches. Preserve within-sequence history including edge keys.
set -euo pipefail
unset HISTORY2 AUTH PRIME_LONG HOLD NOTRACE VERSIONS SIDE SAMPLE_RSS FOOTPRINT ZEROS3_XD_PROG_CACHE_MIB PROFILE
export ZEROS3_G1_RETIRE_ALL=1 OBSERVE_WIN=1 OBSERVE_XD=1 PERIOD_US=8000 GOMAXPROCS=2 ZEROS3_WINDOW_CACHE_MIB=16
case "$2" in
 whole) export HOLD=1 ZEROS3_WINDOW_CACHE_MIB=24 CASES='exe/0/3/8 exe/4177/3/23 exe/0/2/9';;
 compiler) export HOLD=1 CASES='exe/1111/1/43 exe/3167/1/33 exe/5093/4/41';;
 held|alone)
  scratch=$(mktemp -d "${TMPDIR:?}/vintage.XXXXXX")
  mkdir "$scratch/bin"
  ln -s "$(go env GOROOT)/pkg/tool/linux_amd64/vet" "$scratch/bin/go"
  export GOROOT=$scratch CASES='exe/1223/2/139 exe/3913/2/95 exe/56/3/599'
  if [[ "$2" == held ]];then export SIDE='tiny medium';fi;;
 *) exit 2;;
esac
echo "diagnostic=$2"
[[ $("$1" -test.list '^TestAstraLab$') == TestAstraLab ]]
python3 "$(dirname "$0")/noise.py" "$1" -test.run '^TestAstraLab$'
