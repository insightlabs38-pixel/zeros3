#!/bin/bash
# Matched signed profiles without trace counters. Profiles cover only
# serving, both HTTP endpoints and runtime work in this process.
set -euo pipefail
unset STRIPES PREVIEW_KIB ZEROS3_CHUNK_CACHE_MIB AUTH PRIME_LONG HOLD NOTRACE ZEROS3_G1_RETIRE_ALL VERSIONS SIDE SAMPLE_RSS FOOTPRINT ZEROS3_WINDOW_CACHE_MIB ZEROS3_PIPE_STREAMS ZEROS3_PIPE_WORKERS GOMAXPROCS PROFILE RUN_KIB OBSERVE_WIN OBSERVE_LONG ZEROS3_PIPE_INFLIGHT_MIB ZEROS3_PIPE_MIN_MIB ZEROS3_PIPE_RUN_KIB
export PERIOD_US=40000 NOTRACE=1 ZEROS3_WINDOW_CACHE_MIB=0
case "$2" in
 raw) export CASES='bulk/0/4/133';;
 compressed) export CASES='exe/0/1/23';;
 queued) export ZEROS3_PIPE_STREAMS=10 CASES="exe/5153/4/63 exe/0/10/59 exe/5153/4/63";;
 *) exit 2;;
esac
d=$(mktemp -d "${TMPDIR:?}/inputprof.XXXXXX")
export PROFILE=$d/cpu
[[ $("$1" -test.list '^TestAstraLab$') == TestAstraLab ]]
python3 "$(dirname "$0")/noise.py" "$1" -test.run '^TestAstraLab$'
go tool pprof -top -nodecount=30 "$1" "$PROFILE"
go tool pprof -top -cum -nodefraction=0 -nodecount=50 -show='zeros3\.|compress/flate|syscall\.|internal/poll|runtime.memmove' "$1" "$PROFILE"
