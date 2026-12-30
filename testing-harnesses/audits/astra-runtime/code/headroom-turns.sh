#!/bin/bash
# Signed, exact paths with a shared physical pack in each process.
set -euo pipefail
unset ASTRA_MATCH BURSTS STRIPES PREVIEW_KIB ZEROS3_CHUNK_CACHE_MIB AUTH PRIME_LONG HOLD NOTRACE ZEROS3_G1_RETIRE_ALL VERSIONS SIDE SAMPLE_RSS FOOTPRINT ZEROS3_WINDOW_CACHE_MIB ZEROS3_PIPE_STREAMS ZEROS3_PIPE_WORKERS GOMAXPROCS PROFILE RUN_KIB OBSERVE_WIN OBSERVE_LONG ZEROS3_PIPE_RUN_KIB ZEROS3_PIPE_INFLIGHT_MIB ZEROS3_PIPE_MIN_MIB
export PERIOD_US=40000 ZEROS3_WINDOW_CACHE_MIB=0
case "$2" in
 native) export CASES='exe/0/1/13 exe/0/2/25 exe/0/7/31 bulk/0/4/37';;
 mixed) export AUTH=1 SIDE="long-hist4 tiny" ASTRA_MATCH=burst CASES=exe/0/7/29;;
 early) export ZEROS3_CHUNK_CACHE_MIB=0 PREVIEW_KIB=309 CASES="exe/0/6/79 exe/309/6/79";;
 held)
    dir=$(mktemp -d "${TMPDIR:?}/headroom.XXXXXX")
    mkdir "$dir/bin"
    ln -s "$(go env GOROOT)/pkg/tool/linux_amd64/vet" "$dir/bin/go"
    export GOROOT=$dir CASES='exe/0/5/31 exe/4673/3/43';;
 *) exit 2;;
esac
echo "diagnostic=$2"
[[ $("$1" -test.list '^TestAstraLab$') == TestAstraLab ]]
python3 "$(dirname "$0")/noise.py" "$1" -test.run '^TestAstraLab$'
