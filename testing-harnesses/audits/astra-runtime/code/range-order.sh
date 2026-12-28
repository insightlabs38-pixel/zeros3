#!/bin/bash
# One process in a balanced comparison. Same two-P vet fixture and paced
# history and tiny traffic as held. OS caches may be warm even in cell 1.
set -euo pipefail
unset STRIPES PREVIEW_KIB ZEROS3_CHUNK_CACHE_MIB AUTH PRIME_LONG HOLD NOTRACE ZEROS3_G1_RETIRE_ALL VERSIONS SIDE SAMPLE_RSS FOOTPRINT ZEROS3_WINDOW_CACHE_MIB ZEROS3_PIPE_STREAMS ZEROS3_PIPE_WORKERS GOMAXPROCS PROFILE
export PERIOD_US=40000 ZEROS3_WINDOW_CACHE_MIB=0
scratch=$(mktemp -d "${TMPDIR:?}/rorder.XXXXXX")
mkdir "$scratch/bin"
ln -s "$(go env GOROOT)/pkg/tool/linux_amd64/vet" "$scratch/bin/go"
export GOROOT=$scratch AUTH=1 SIDE='long-hist4 tiny' GOMAXPROCS=2
export CASES='exe/4673/3/118 exe/4673/3/118 bulk/4673/3/118 exe/4673/3/118'
case "$2" in BR|CD|CE) ;; *) exit 2;; esac
echo "arm=$2 HOLD=0 NOTRACE=0 AUTH=1 set=range"
[[ $("$1" -test.list '^TestAstraLab$') == TestAstraLab ]]
python3 "$(dirname "$0")/noise.py" "$1" -test.run '^TestAstraLab$'
