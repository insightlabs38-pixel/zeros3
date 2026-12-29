#!/bin/bash
set -euo pipefail
unset ASTRA_WAVES ASTRA_MATCH STRIPES PREVIEW_KIB ZEROS3_CHUNK_CACHE_MIB AUTH PRIME_LONG HOLD NOTRACE ZEROS3_G1_RETIRE_ALL VERSIONS SIDE SAMPLE_RSS FOOTPRINT ZEROS3_WINDOW_CACHE_MIB ZEROS3_PIPE_STREAMS ZEROS3_PIPE_WORKERS GOMAXPROCS PROFILE RUN_KIB OBSERVE_WIN OBSERVE_LONG
export PERIOD_US=40000 ZEROS3_WINDOW_CACHE_MIB=0
case "$2" in
 ordinary) export ASTRA_MATCH=burst SIDE="medium tiny" PERIOD_US=8000 CASES="exe/0/1/17 exe/0/4/36 bulk/0/4/53";;
 raw2|raw3) export ASTRA_MATCH=burst GOMAXPROCS=${2#raw} ZEROS3_PIPE_WORKERS=2 ZEROS3_PIPE_STREAMS=1 SIDE="medium tiny" PERIOD_US=8000 CASES="bulk/0/4/53";;
 mixed) export ASTRA_MATCH=burst AUTH=1 SIDE="long-hist4 tiny" CASES="exe/0/2/32";;
 waves) export ASTRA_WAVES=1 ASTRA_MATCH=burst AUTH=1 SIDE="long-hist4 tiny" CASES="exe/0/2/32";;
 early) export PREVIEW_KIB=309 ZEROS3_CHUNK_CACHE_MIB=0 CASES="exe/0/6/77";;
 held)
    scratch=$(mktemp -d "${TMPDIR:?}/converge.XXXXXX")
    mkdir "$scratch/bin"
    ln -s "$(go env GOROOT)/pkg/tool/linux_amd64/vet" "$scratch/bin/go"
    export GOROOT=$scratch ASTRA_MATCH=burst AUTH=1 SIDE="long-hist4 tiny" CASES="exe/0/5/39";;
 *) exit 2;;
esac
# historyFinish refers to medium in ordinary
echo "diagnostic=$2"
[[ $("$1" -test.list '^TestAstraLab$') == TestAstraLab ]]
python3 "$(dirname "$0")/noise.py" "$1" -test.run '^TestAstraLab$'
