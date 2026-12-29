#!/bin/bash
# One fresh store per profile. CPU covers serving only. Compare totals for
# identical request counts. Sampled process CPU includes both endpoints.
set -euo pipefail
unset STRIPES PREVIEW_KIB ZEROS3_CHUNK_CACHE_MIB AUTH PRIME_LONG HOLD NOTRACE ZEROS3_G1_RETIRE_ALL VERSIONS SIDE SAMPLE_RSS FOOTPRINT ZEROS3_WINDOW_CACHE_MIB ZEROS3_PIPE_STREAMS ZEROS3_PIPE_WORKERS GOMAXPROCS PROFILE
export PERIOD_US=40000 NOTRACE=1 ZEROS3_WINDOW_CACHE_MIB=0 ZEROS3_PIPE_STREAMS=10 CASES=exe/0/10/117
d=$(mktemp -d "${TMPDIR:?}/momentumprof.XXXXXX")
export PROFILE=$d/cpu
[[ $("$1" -test.list '^TestAstraLab$') == TestAstraLab ]]
python3 "$(dirname "$0")/noise.py" "$1" -test.run '^TestAstraLab$'
go tool pprof -top -nodecount=18 "$1" "$PROFILE"
go tool pprof -top -cum -nodefraction=0 -nodecount=36 -show='zeros3\.|compress/flate' "$1" "$PROFILE"
