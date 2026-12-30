#!/bin/bash
# Signed, exact paths with a shared physical pack in each process.
set -euo pipefail
unset STRIPES PREVIEW_KIB ZEROS3_CHUNK_CACHE_MIB AUTH PRIME_LONG HOLD NOTRACE ZEROS3_G1_RETIRE_ALL VERSIONS SIDE SAMPLE_RSS FOOTPRINT ZEROS3_WINDOW_CACHE_MIB ZEROS3_PIPE_STREAMS ZEROS3_PIPE_WORKERS GOMAXPROCS PROFILE RUN_KIB OBSERVE_WIN OBSERVE_LONG
export PERIOD_US=40000 ZEROS3_WINDOW_CACHE_MIB=0
case "$2" in
 mixed) export ZEROS3_PIPE_STREAMS=10 CASES='exe/5153/4/21 exe/0/10/23 exe/5153/4/21';;
 ordinary) export CASES='bulk/0/4/33 exe/0/2/15 exe/4791/3/21';;
 held)
    dir=$(mktemp -d "${TMPDIR:?}/exchangeheld.XXXXXX")
    mkdir "$dir/bin"
    ln -s "$(go env GOROOT)/pkg/tool/linux_amd64/vet" "$dir/bin/go"
    export GOROOT=$dir ZEROS3_PIPE_WORKERS=2 ZEROS3_PIPE_STREAMS=7 GOMAXPROCS=2 CASES='exe/4673/3/25 exe/0/7/23 exe/4673/3/25';;
 *) exit 2;;
esac
echo "diagnostic=$2"
[[ $("$1" -test.list '^TestAstraLab$') == TestAstraLab ]]
python3 "$(dirname "$0")/noise.py" "$1" -test.run '^TestAstraLab$'
