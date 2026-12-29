#!/bin/bash
set -euo pipefail
unset ASTRA_MATCH TIGHT_PAGES STRIPES PREVIEW_KIB ZEROS3_CHUNK_CACHE_MIB AUTH PRIME_LONG HOLD NOTRACE ZEROS3_G1_RETIRE_ALL VERSIONS SIDE SAMPLE_RSS FOOTPRINT ZEROS3_WINDOW_CACHE_MIB ZEROS3_PIPE_STREAMS ZEROS3_PIPE_WORKERS GOMAXPROCS PROFILE RUN_KIB OBSERVE_WIN OBSERVE_LONG
export ZEROS3_WINDOW_CACHE_MIB=0 ASTRA_MATCH=burst PERIOD_US=40000 AUTH=1 SIDE='long-hist4 tiny'
case "$2" in
 mixed|tight)
    if [[ $2 == tight ]];then export TIGHT_PAGES=1;fi
    export CASES='exe/0/10/47';;
 held)
    scratch=$(mktemp -d "${TMPDIR:?}/frontier.XXXXXX")
    mkdir "$scratch/bin"
    ln -s "$(go env GOROOT)/pkg/tool/linux_amd64/vet" "$scratch/bin/go"
    export GOROOT=$scratch GOMAXPROCS=2 SIDE='medium tiny' PERIOD_US=8000 CASES='exe/4673/3/56 exe/0/7/39';;
 *) exit 2;;
esac
echo "diagnostic=$2"
[[ $("$1" -test.list '^TestAstraLab$') == TestAstraLab ]]
python3 "$(dirname "$0")/noise.py" "$1" -test.run '^TestAstraLab$'
