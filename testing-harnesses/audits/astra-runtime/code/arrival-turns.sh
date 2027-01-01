#!/bin/bash
set -euo pipefail
unset LAG_START PAIRED STRIPES ZEROS3_PIPE_MIN_MIB ZEROS3_PIPE_RUN_KIB ZEROS3_PIPE_INFLIGHT_MIB PREVIEW_KIB AUTH PRIME_LONG HOLD NOTRACE ZEROS3_G1_RETIRE_ALL VERSIONS SIDE SAMPLE_RSS FOOTPRINT ZEROS3_PIPE_STREAMS ZEROS3_PIPE_WORKERS GOMAXPROCS PROFILE RUN_KIB OBSERVE_WIN OBSERVE_LONG
export NOTRACE=1 ZEROS3_CHUNK_CACHE_MIB=0 ZEROS3_WINDOW_CACHE_MIB=0 PERIOD_US=40000
case "$2" in
 compiler) export HOLD=1 GOMAXPROCS=2 CASES='exe/0/5/33 exe/0/2/26';;
 paced) export HOLD=1 GOMAXPROCS=2 LAG_START=1 CASES='exe/0/5/20';;
 ordinary) export CASES='exe/0/7/49 exe/0/1/11';;
 held)
   dir=$(mktemp -d "${TMPDIR:?}/eri.XXXXXX")
   mkdir "$dir/bin"
   ln -s "$(go env GOROOT)/pkg/tool/linux_amd64/link" "$dir/bin/go"
   export GOROOT=$dir GOMAXPROCS=2 CASES='exe/0/4/67';;
 *) exit 2;;
esac
echo "diagnostic=$2"
[[ $("$1" -test.list '^TestAstraLab$') == TestAstraLab ]]
python3 "$(dirname "$0")/noise.py" "$1" -test.run '^TestAstraLab$'
