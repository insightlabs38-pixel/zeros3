#!/bin/bash
# Signed, exact paths with a shared physical pack in each process.
set -euo pipefail
unset ASTRA_MATCH BURSTS STRIPES PREVIEW_KIB ZEROS3_CHUNK_CACHE_MIB AUTH PRIME_LONG HOLD NOTRACE ZEROS3_G1_RETIRE_ALL VERSIONS SIDE SAMPLE_RSS FOOTPRINT ZEROS3_WINDOW_CACHE_MIB ZEROS3_PIPE_STREAMS ZEROS3_PIPE_WORKERS GOMAXPROCS PROFILE RUN_KIB OBSERVE_WIN OBSERVE_LONG ZEROS3_PIPE_RUN_KIB ZEROS3_PIPE_INFLIGHT_MIB ZEROS3_PIPE_MIN_MIB
export PERIOD_US=40000 ZEROS3_WINDOW_CACHE_MIB=0
case "$2" in
 lone) export CASES='exe/0/1/23';;
 cut) export ZEROS3_CHUNK_CACHE_MIB=0 PREVIEW_KIB=309 CASES='exe/0/1/73 exe/309/1/73';;
 later) export ZEROS3_CHUNK_CACHE_MIB=0 PREVIEW_KIB=1171 CASES='exe/0/1/41 exe/1171/1/41';;
 busy) export CASES='exe/0/2/27 exe/0/7/37 bulk/0/4/37';;
 other)
    dir=$(mktemp -d "${TMPDIR:?}/headroom.XXXXXX")
    mkdir "$dir/bin"
    ln -s "$(go env GOROOT)/pkg/tool/linux_amd64/vet" "$dir/bin/go"
    export GOROOT=$dir CASES='exe/0/1/27 exe/4673/3/43';;
 *) exit 2;;
esac
echo "diagnostic=$2"
[[ $("$1" -test.list '^TestAstraLab$') == TestAstraLab ]]
python3 "$(dirname "$0")/noise.py" "$1" -test.run '^TestAstraLab$'
