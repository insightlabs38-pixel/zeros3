#!/bin/bash
# Use BHI again with a raw-first control followed by disjoint ranges.
# Separate and held groups avoid duplicate payload demand and
# full-object transfers. Compare classes and dispatch separately.
set -euo pipefail
unset PREVIEW_KIB RUN_KIB AUTH PRIME_LONG HOLD NOTRACE ZEROS3_G1_RETIRE_ALL VERSIONS SIDE SAMPLE_RSS FOOTPRINT
export STRIPES=1 ZEROS3_CHUNK_CACHE_MIB=0 ZEROS3_WINDOW_CACHE_MIB=0
export GOMAXPROCS=3 ZEROS3_PIPE_WORKERS=2 ZEROS3_PIPE_STREAMS=4 PERIOD_US=8000
case $2 in
 quiet) unset STRIPES ZEROS3_CHUNK_CACHE_MIB;export ZEROS3_PIPE_STREAMS=1 SIDE="tiny medium" CASES="bulk/0/4/191 exe/0/4/61";order="base wave wave base base wave";;
 separate) export CASES='exe/4251/3/189 exe/5501/3/171'; order='class wave base base wave class';;
 held) export HOLD=1 CASES='exe/6107/4/157'; order='wave base class class base wave';;
 *) exit 2;;
esac
for arm in $order;do
 echo "arm=$arm HOLD=${HOLD:-0} NOTRACE=0 AUTH=0 set=$2"
 [[ $("$1" -test.list '^TestAstraLab$') == TestAstraLab ]]
 OUTPUT_POLICY=$arm python3 "$(dirname "$0")/noise.py" "$1" -test.run '^TestAstraLab$'
done
