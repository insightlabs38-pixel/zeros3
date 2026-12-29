#!/bin/bash
set -euo pipefail
unset STRIPES PREVIEW_KIB ZEROS3_CHUNK_CACHE_MIB AUTH PRIME_LONG HOLD NOTRACE ZEROS3_G1_RETIRE_ALL VERSIONS SIDE SAMPLE_RSS FOOTPRINT ZEROS3_WINDOW_CACHE_MIB ZEROS3_PIPE_STREAMS ZEROS3_PIPE_WORKERS GOMAXPROCS PROFILE RUN_KIB OBSERVE_WIN OBSERVE_LONG
export ZEROS3_WINDOW_CACHE_MIB=0 PERIOD_US=40000
case "$2" in
 ordinary) export CASES='exe/4791/5/45 exe/7043/6/36 bulk/4517/3/63';;
 staggered)
   scratch=$(mktemp -d "${TMPDIR:?}/cxi.XXXXXX")
   mkdir "$scratch/bin"
   ln -s "$(go env GOROOT)/pkg/tool/linux_amd64/vet" "$scratch/bin/go"
   export GOROOT=$scratch GOMAXPROCS=2 CASES='exe/4673/3/48';;
 held)
   scratch=$(mktemp -d "${TMPDIR:?}/cxh.XXXXXX")
   mkdir "$scratch/bin"
   ln -s "$(go env GOROOT)/pkg/tool/linux_amd64/link" "$scratch/bin/go"
   export GOROOT=$scratch CASES="exe/4429/4/48";;
 disjoint) export HOLD=1 STRIPES=1 ZEROS3_CHUNK_CACHE_MIB=0 ZEROS3_PIPE_WORKERS=1 CASES='exe/4251/5/45';;
 *) exit 2;;
esac
echo "diagnostic=$2"
[[ $("$1" -test.list '^TestAstraLab$') == TestAstraLab ]]
python3 "$(dirname "$0")/noise.py" "$1" -test.run '^TestAstraLab$'
