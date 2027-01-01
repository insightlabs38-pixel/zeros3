#!/bin/bash
set -euo pipefail
unset STRIPES PREVIEW_KIB AUTH PRIME_LONG HOLD NOTRACE ZEROS3_G1_RETIRE_ALL VERSIONS SIDE SAMPLE_RSS FOOTPRINT ZEROS3_PIPE_STREAMS ZEROS3_PIPE_WORKERS GOMAXPROCS PROFILE RUN_KIB OBSERVE_WIN OBSERVE_LONG
export ZEROS3_CHUNK_CACHE_MIB=0 ZEROS3_WINDOW_CACHE_MIB=0 PERIOD_US=40000
case "$2" in
 compiler) export HOLD=1 GOMAXPROCS=2 CASES='exe/0/5/33 exe/4253/3/47';;
 serial) export HOLD=1 GOMAXPROCS=2 ZEROS3_PIPE_WORKERS=1 CASES='exe/0/5/33';;
 sparse) export HOLD=1 STRIPES=1 ZEROS3_PIPE_WORKERS=1 CASES='exe/4251/5/45';;
 control) export CASES='exe/0/1/19 bulk/0/4/35';;
 held)
   dir=$(mktemp -d "${TMPDIR:?}/eji.XXXXXX")
   mkdir "$dir/bin"
   ln -s "$(go env GOROOT)/pkg/tool/linux_amd64/link" "$dir/bin/go"
   export GOROOT=$dir GOMAXPROCS=2 CASES='exe/0/4/41 exe/1543/3/69';;
 *) exit 2;;
esac
echo "diagnostic=$2"
[[ $("$1" -test.list '^TestAstraLab$') == TestAstraLab ]]
python3 "$(dirname "$0")/noise.py" "$1" -test.run '^TestAstraLab$'
