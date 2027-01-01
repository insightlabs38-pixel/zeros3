#!/bin/bash
# Fixed request counts, no side traffic. Follow a whole warm-up with
# ranges or run ranges alone to expose decisions without a producer.
set -euo pipefail
unset HISTORY2 AUTH PRIME_LONG HOLD NOTRACE VERSIONS SIDE SAMPLE_RSS FOOTPRINT ZEROS3_XD_PROG_CACHE_MIB PROFILE ZEROS3_CHUNK_CACHE_MIB
export ZEROS3_G1_RETIRE_ALL=1 OBSERVE_WIN=1 OBSERVE_XD=1 PERIOD_US=8000 GOMAXPROCS=2 ZEROS3_WINDOW_CACHE_MIB=24
case "$2" in
 warm) export HOLD=1 CASES='exe/0/1/7 exe/4177/3/61 exe/0/1/9';;
 cold) export HOLD=1 CASES='exe/4177/8/57';;
 held)
  scratch=$(mktemp -d "${TMPDIR:?}/loans.XXXXXX")
  mkdir "$scratch/bin"
  ln -s "$(go env GOROOT)/pkg/tool/linux_amd64/vet" "$scratch/bin/go"
  export GOROOT=$scratch ZEROS3_WINDOW_CACHE_MIB=16 CASES='exe/1223/2/77 exe/3913/2/67 exe/56/3/311';;
 *) exit 2;;
esac
echo "diagnostic=$2"
[[ $("$1" -test.list '^TestAstraLab$') == TestAstraLab ]]
python3 "$(dirname "$0")/noise.py" "$1" -test.run '^TestAstraLab$'
