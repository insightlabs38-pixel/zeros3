#!/bin/bash
# Same CF lab and workload, with two extra counters on CL. On the
# native three-P host the default stream limit of one excludes demand
# sharing among pipeline readers. Use wide and queued as positive controls.
set -euo pipefail
unset ASTRA_MATCH STRIPES PREVIEW_KIB ZEROS3_CHUNK_CACHE_MIB AUTH PRIME_LONG HOLD NOTRACE ZEROS3_G1_RETIRE_ALL VERSIONS SIDE SAMPLE_RSS FOOTPRINT ZEROS3_WINDOW_CACHE_MIB ZEROS3_PIPE_STREAMS ZEROS3_PIPE_WORKERS GOMAXPROCS PROFILE RUN_KIB OBSERVE_WIN OBSERVE_LONG
export PERIOD_US=40000 ZEROS3_WINDOW_CACHE_MIB=0
case "$2" in
 ordinary) export SIDE='medium tiny' PERIOD_US=8000 CASES='exe/0/1/29 exe/0/4/41 bulk/0/4/57';;
 wide) export GOMAXPROCS=4 SIDE='medium tiny' PERIOD_US=8000 CASES='exe/0/2/39 exe/0/4/41 bulk/0/4/57';;
 queued) export ZEROS3_PIPE_STREAMS=10 AUTH=1 SIDE='long-hist4 tiny' CASES='exe/0/10/37 bulk/0/6/45';;
 early) export ZEROS3_PIPE_STREAMS=10 PREVIEW_KIB=309 ZEROS3_CHUNK_CACHE_MIB=0 CASES='exe/0/6/74 exe/309/6/74';;
 held)
   scratch=$(mktemp -d "${TMPDIR:?}/reassess.XXXXXX")
   mkdir "$scratch/bin"
   ln -s "$(go env GOROOT)/pkg/tool/linux_amd64/vet" "$scratch/bin/go"
   export GOROOT=$scratch AUTH=1 SIDE='long-hist4 tiny' GOMAXPROCS=2 ZEROS3_PIPE_WORKERS=2 ZEROS3_PIPE_STREAMS=7 CASES='exe/4673/3/57 exe/0/7/39'
   ;;
 *) exit 2;;
esac
# HistoryFinish in the wide log denotes the medium side client.
case "$2" in queued|held|wide) export ASTRA_MATCH=burst;; esac
echo "diagnostic=$2"
[[ $("$1" -test.list '^TestAstraLab$') == TestAstraLab ]]
python3 "$(dirname "$0")/noise.py" "$1" -test.run '^TestAstraLab$'
