#!/bin/bash
set -euo pipefail
unset ASTRA_MATCH STRIPES PREVIEW_KIB ZEROS3_CHUNK_CACHE_MIB AUTH PRIME_LONG HOLD NOTRACE ZEROS3_G1_RETIRE_ALL VERSIONS SIDE SAMPLE_RSS FOOTPRINT ZEROS3_WINDOW_CACHE_MIB ZEROS3_PIPE_STREAMS ZEROS3_PIPE_WORKERS GOMAXPROCS PROFILE RUN_KIB OBSERVE_WIN OBSERVE_LONG
export PERIOD_US=40000 OBSERVE_WIN=1
case "$2" in
 burst|steady) export ASTRA_MATCH=$2 AUTH=1 SIDE='long-hist4 tiny' CASES='exe/0/9/45';;
 mixed) export AUTH=1 SIDE='long-hist4 tiny' CASES='exe/0/9/45';;
 foreground) export CASES='exe/0/4/40';;
 held|balanced)
   if [[ $2 == balanced ]];then export ASTRA_MATCH=steady;fi
   scratch=$(mktemp -d "${TMPDIR:?}/turns.XXXXXX")
   mkdir "$scratch/bin"
   ln -s "$(go env GOROOT)/pkg/tool/linux_amd64/vet" "$scratch/bin/go"
   export GOROOT=$scratch GOMAXPROCS=2 ZEROS3_WINDOW_CACHE_MIB=16 AUTH=1 SIDE='long-hist4 tiny' CASES='exe/0/7/49';;
 *) exit 2;;
esac
echo "diagnostic=$2"
[[ $("$1" -test.list '^TestAstraLab$') == TestAstraLab ]]
python3 "$(dirname "$0")/noise.py" "$1" -test.run '^TestAstraLab$'
