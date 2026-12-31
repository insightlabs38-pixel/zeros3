#!/bin/bash
# Two bypass positions, CW, DX. Each arm starts from cold application caches.
set -euo pipefail
unset STRIPES PREVIEW_KIB ZEROS3_CHUNK_CACHE_MIB AUTH PRIME_LONG HOLD NOTRACE ZEROS3_G1_RETIRE_ALL VERSIONS SIDE SAMPLE_RSS FOOTPRINT ZEROS3_WINDOW_CACHE_MIB ZEROS3_PIPE_STREAMS ZEROS3_PIPE_WORKERS GOMAXPROCS PROFILE RUN_KIB OBSERVE_WIN OBSERVE_LONG ASTRA_MATCH BURSTS ZEROS3_PIPE_RUN_KIB ZEROS3_PIPE_INFLIGHT_MIB ZEROS3_PIPE_MIN_MIB
export PERIOD_US=40000 OBSERVE_WIN=1
case "$2" in
 nine)
  export CASES='exe/0/1/4 exe/0/9/45' ;;
 held|only|clockless)
  scratch=$(mktemp -d "${TMPDIR:?}/turns.XXXXXX")
  mkdir "$scratch/bin"
  ln -s "$(go env GOROOT)/pkg/tool/linux_amd64/link" "$scratch/bin/go"
  export GOROOT=$scratch GOMAXPROCS=2 ZEROS3_WINDOW_CACHE_MIB=12
  export CASES='exe/0/1/4 exe/4253/3/43 exe/1543/3/113'
  if [[ $2 == only ]];then export CASES='exe/1543/3/113';fi
  if [[ $2 == clockless ]];then export ZEROS3_CHUNK_CACHE_MIB=0;fi ;;
 *) exit 2;;
esac
echo "diagnostic=$2"
[[ $("$1" -test.list '^TestAstraLab$') == TestAstraLab ]]
python3 "$(dirname "$0")/noise.py" "$1" -test.run '^TestAstraLab$'
