#!/bin/bash
# One verified pack per shape, a freshly restored cache and descriptor
# before each arm. Only the first signed whole gets an eviction request.
set -euo pipefail
unset STRIPES PREVIEW_KIB AUTH PRIME_LONG HOLD NOTRACE ZEROS3_G1_RETIRE_ALL VERSIONS SIDE SAMPLE_RSS FOOTPRINT ZEROS3_PIPE_STREAMS ZEROS3_PIPE_WORKERS GOMAXPROCS PROFILE RUN_KIB OBSERVE_WIN OBSERVE_LONG ASTRA_MATCH BURSTS ZEROS3_PIPE_RUN_KIB ZEROS3_PIPE_INFLIGHT_MIB ZEROS3_PIPE_MIN_MIB
export PERIOD_US=40000 ZEROS3_WINDOW_CACHE_MIB=0 ZEROS3_CHUNK_CACHE_MIB=16
case "$2" in
 blocks) export ISLAND_GROUP=11 CASES='exe/0/1/1 exe/0/1/7 exe/0/6/21';;
 holes) export ISLAND_GROUP=3 CASES='exe/0/1/1 exe/0/1/7 exe/0/6/21';;
 held) export HOLD=1 GOMAXPROCS=2 ISLAND_GROUP=7 ZEROS3_CHUNK_CACHE_MIB=24 CASES='exe/0/1/1 exe/0/4/13 exe/5813/3/31';;
 *) exit 2;;
esac
[[ $("$1" -test.list '^TestAstraLab$') == TestAstraLab ]]
echo "set=$2 group=$ISLAND_GROUP chunkMiB=$ZEROS3_CHUNK_CACHE_MIB"
python3 "$(dirname "$0")/noise.py" "$1" -test.run '^TestAstraLab$'
