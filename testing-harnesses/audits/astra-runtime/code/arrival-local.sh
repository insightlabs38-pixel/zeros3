#!/bin/bash
# Switch trace only between processes. Each process includes bypass twice.
set -euo pipefail
unset LAG_START PAIRED STRIPES ZEROS3_PIPE_MIN_MIB ZEROS3_PIPE_RUN_KIB ZEROS3_PIPE_INFLIGHT_MIB PREVIEW_KIB AUTH PRIME_LONG HOLD NOTRACE ZEROS3_G1_RETIRE_ALL VERSIONS SIDE SAMPLE_RSS FOOTPRINT ZEROS3_PIPE_STREAMS ZEROS3_PIPE_WORKERS GOMAXPROCS PROFILE RUN_KIB OBSERVE_WIN OBSERVE_LONG
export ZEROS3_CHUNK_CACHE_MIB=0 ZEROS3_WINDOW_CACHE_MIB=0 PERIOD_US=40000 GOMAXPROCS=2
case "$2" in
 plain|traced|repeat|last)
  export HOLD=1 CASES='exe/0/5/33'
  if [[ $2 == plain || $2 == last ]];then export NOTRACE=1;fi;;
 pair) export HOLD=1 NOTRACE=1 CASES='exe/0/2/26';;
 held)
  scratch=$(mktemp -d "${TMPDIR:?}/erl.XXXXXX")
  mkdir "$scratch/bin"
  ln -s "$(go env GOROOT)/pkg/tool/linux_amd64/link" "$scratch/bin/go"
  export GOROOT=$scratch NOTRACE=1 CASES='exe/0/4/67';;
 *) exit 2;;
esac
echo "diagnostic=$2 off=${NOTRACE:-0}"
[[ $("$1" -test.list '^TestAstraLab$') == TestAstraLab ]]
python3 "$(dirname "$0")/noise.py" "$1" -test.run '^TestAstraLab$'
