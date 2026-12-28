#!/bin/bash
# Matched CA diagnostic only. One warm quartet then a Williams square.
set -euo pipefail
if [[ $# == 3 ]];then exec bash "$(dirname "$0")/dispatch-serial.sh" "$@";fi
unset STRIPES PREVIEW_KIB ZEROS3_CHUNK_CACHE_MIB AUTH PRIME_LONG HOLD NOTRACE ZEROS3_G1_RETIRE_ALL VERSIONS SIDE SAMPLE_RSS FOOTPRINT ZEROS3_WINDOW_CACHE_MIB ZEROS3_PIPE_STREAMS ZEROS3_PIPE_WORKERS GOMAXPROCS PROFILE
export PERIOD_US=40000 ZEROS3_WINDOW_CACHE_MIB=0
case "$2" in
 raw) export GOMAXPROCS=4;spec=bulk/0/4/93;;
 wider) export GOMAXPROCS=4;spec=exe/0/4/34;;
 solo) export SIDE="tiny medium" PERIOD_US=8000;spec=exe/0/1/21;;
 ordinary) export SIDE="tiny medium" PERIOD_US=8000;spec=exe/0/4/36;;
 soloCut) export PREVIEW_KIB=309 ZEROS3_CHUNK_CACHE_MIB=0;spec=exe/0/1/42;;
 early) export PREVIEW_KIB=309 ZEROS3_CHUNK_CACHE_MIB=0 ZEROS3_PIPE_STREAMS=8;spec=exe/0/6/82;;
 queue) export ZEROS3_PIPE_STREAMS=16 ZEROS3_PIPE_WORKERS=3;spec=exe/0/10/42;;
 *) exit 2;;
esac
CASES=
for arm in BR BV BX CA  BR BV CA BX  BV BX BR CA  BX CA BV BR  CA BR BX BV;do
 case "$2" in
  solo|ordinary|soloCut) case "$arm" in BX) arm=CW;;CA) arm=CB;;esac;;
 esac
 CASES+=" $arm:$spec"
done
export CASES
echo "set=$2"
[[ $("$1" -test.list '^TestAstraLab$') == TestAstraLab ]]
python3 "$(dirname "$0")/noise.py" "$1" -test.run '^TestAstraLab$' -test.timeout 12m
