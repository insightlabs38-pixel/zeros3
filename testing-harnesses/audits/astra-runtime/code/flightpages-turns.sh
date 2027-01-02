#!/bin/bash
# One native-image diagnostic with duplicate bypasses. Wide deliberately
# admits multiple pipelines to distinguish flight opportunity from cost.
set -euo pipefail
unset LAG_START PAIRED STRIPES PREVIEW_KIB AUTH PRIME_LONG HOLD NOTRACE ZEROS3_G1_RETIRE_ALL VERSIONS SIDE SAMPLE_RSS FOOTPRINT ZEROS3_PIPE_STREAMS ZEROS3_PIPE_WORKERS GOMAXPROCS PROFILE RUN_KIB OBSERVE_WIN OBSERVE_LONG ASTRA_MATCH BURSTS ZEROS3_PIPE_RUN_KIB ZEROS3_PIPE_INFLIGHT_MIB ZEROS3_PIPE_MIN_MIB
export ZEROS3_CHUNK_CACHE_MIB=0 ZEROS3_WINDOW_CACHE_MIB=0 PERIOD_US=40000
case "$2" in
 compiler) export GOMAXPROCS=2 HOLD=1 CASES='exe/0/5/33 exe/0/2/26';;
 ordinary) export CASES='exe/0/7/47 bulk/0/4/35';;
 wide) export ZEROS3_PIPE_STREAMS=4 CASES='exe/0/4/43';;
 held)
   scratch=$(mktemp -d "${TMPDIR:?}/evi.XXXXXX")
   mkdir "$scratch/bin"
   ln -s "$(go env GOROOT)/pkg/tool/linux_amd64/vet" "$scratch/bin/go"
   export GOROOT=$scratch CASES='exe/0/5/53 exe/4673/3/47';;
 *) exit 2;;
esac
echo "diagnostic=$2"
[[ $("$1" -test.list '^TestAstraLab$') == TestAstraLab ]]
python3 "$(dirname "$0")/noise.py" "$1" -test.run '^TestAstraLab$'
