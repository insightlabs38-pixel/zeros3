#!/bin/bash
# Profile the active signed local pipeline. Exclude compaction from the
# CPU profile. The allocation profile is inclusive, filtered by reader.
set -euo pipefail
unset AUTH HOLD STRIPES NOTRACE SIDE SAMPLE_RSS FOOTPRINT PREVIEW_KIB DISCONNECT_EVERY GOMAXPROCS ZEROS3_G1_RETIRE_ALL ZEROS3_PIPE_WORKERS ZEROS3_PIPE_STREAMS ZEROS3_WINDOW_CACHE_MIB ZEROS3_CHUNK_CACHE_MIB
p=$(mktemp -d "${TMPDIR:?}/pack-cost.XXXXXX")
export PERIOD_US=8000
case "$2" in
 active) export CASES='exe/0/4/80';;
 preview) export PREVIEW_KIB=96 ZEROS3_PIPE_STREAMS=8 ZEROS3_CHUNK_CACHE_MIB=0 CASES='exe/0/6/168';;
 pressure) export ZEROS3_PIPE_STREAMS=16 ZEROS3_PIPE_WORKERS=3 CASES='exe/0/10/72';;
 *) exit 2;;
esac
[[ $("$1" -test.list '^TestAstraLab$') == TestAstraLab ]]
PROFILE="$p/cpu" "$1" -test.run '^TestAstraLab$' -test.memprofile "$p/heap" -test.memprofilerate 65536
go tool pprof -top -nodecount=18 "$1" "$p/cpu"
go tool pprof -top -cum -nodecount=20 -ignore 'net/http|internal/poll' "$1" "$p/cpu"
go tool pprof -top -alloc_space -nodecount=15 -nodefraction=0 -focus 'manifestReader|pipeReader|packRunReader|longReader|pipeTask' "$1" "$p/heap"
