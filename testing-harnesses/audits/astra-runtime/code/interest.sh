#!/bin/bash
# First-chunk interest. Compare on X with the unchanged stripe workload.
set -euo pipefail
unset HISTORY2 AUTH PRIME_LONG HOLD ZEROS3_G1_RETIRE_ALL SIDE SAMPLE_RSS FOOTPRINT PROFILE NOTRACE GOMAXPROCS ZEROS3_PIPE_WORKERS ZEROS3_PIPE_STREAMS VERSIONS
export PERIOD_US=5000 ZEROS3_WINDOW_CACHE_MIB=0 APART=1 CASES='exe/4481/3/384'
case "$3" in
 replace) export GOMAXPROCS=2;order="AH XP";;
 serial) export GOMAXPROCS=2;order='AH XP XP AH';;
 common) export APART=0 GOMAXPROCS=2;order='XP AH AH XP';;
 workers) export GOMAXPROCS=2 ZEROS3_PIPE_WORKERS=2 ZEROS3_PIPE_STREAMS=3 NOTRACE=1; order='XP AH AH XP';;
 ordinary) unset ZEROS3_WINDOW_CACHE_MIB; export APART=0 CASES='bulk/0/4/208 exe/0/3/120';order='AH XP XP AH';;
 competing) export APART=0 CASES='exe/0/3/126' SIDE='tiny medium';order='XP AH AH XP';;
 sampled) export APART=0 FOOTPRINT=1 SAMPLE_RSS=1 CASES='bulk/0/10/190';order='AH XP XP AH';;
 held) export HOLD=1 CASES='exe/6073/4/228';order='AH XP XP AH';;
 overlap) export HOLD=1 APART=0 CASES='exe/6073/4/228';order='XP AH AH XP';;
 *) exit 2;;
esac
for arm in $order;do
 case $arm in XP) bin=$1;; AH) bin=$2;; esac
 echo "arm=$arm HOLD=${HOLD:-0} NOTRACE=${NOTRACE:-0} AUTH=0 APART=$APART set=$3"
 [[ $("$bin" -test.list '^TestAstraLab$') == TestAstraLab ]]
 python3 "$(dirname "$0")/usage.py" "$bin" -test.run '^TestAstraLab$'
done
