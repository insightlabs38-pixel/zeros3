#!/bin/bash
# Single named HTTP lab per process, original pin vs cumulative candidate.
# Keep the preceding native reference on packed rows where scheduling changes.
set -euo pipefail
unset STRIPES PREVIEW_KIB ZEROS3_CHUNK_CACHE_MIB AUTH PRIME_LONG HOLD NOTRACE ZEROS3_G1_RETIRE_ALL VERSIONS SIDE SAMPLE_RSS FOOTPRINT ZEROS3_WINDOW_CACHE_MIB ZEROS3_PIPE_STREAMS ZEROS3_PIPE_WORKERS GOMAXPROCS HISTORY2 PROFILE RUN_KIB ZEROS3_XD_PROG_CACHE_MIB OBSERVE_XD OBSERVE_WIN OBSERVE_LONG
export PERIOD_US=8000
name=TestAstraLab
case "$4" in
 ordinary) export SIDE='tiny medium' CASES='exe/0/1/32 bulk/0/4/177 exe/5120/3/128+scrub';order='BN pin pin BN';;
 history) export AUTH=1 HISTORY2=1 SIDE='tiny' CASES='hist4/0/3/321 hist3/3457/3/286';order='pin BN BN pin';;
 retired) export ZEROS3_G1_RETIRE_ALL=1 OBSERVE_XD=1 OBSERVE_WIN=1 CASES='exe/0/3/48 exe/2023/2/226';order='BN pin pin BN';;
 cold) export HOLD=1 ZEROS3_G1_RETIRE_ALL=1 GOMAXPROCS=2 ZEROS3_WINDOW_CACHE_MIB=24 OBSERVE_XD=1 OBSERVE_WIN=1 CASES='exe/0/1/1 exe/0/1/23 exe/4177/3/153';order='pin BN BN pin';;
 local) name=TestAstraLayout;export SIDE='tiny medium' CASES='exe/0/1/41 exe/0/4/65 bulk/0/4/175';order='BJ BN pin pin BN BJ';;
 queued) name=TestAstraLayout;export ZEROS3_PIPE_STREAMS=16 ZEROS3_PIPE_WORKERS=3 SAMPLE_RSS=1 FOOTPRINT=1 NOTRACE=1 CASES='exe/0/10/83';order='BN pin BJ BJ pin BN';;
 held) name=TestAstraLayout;export HOLD=1 GOMAXPROCS=2 ZEROS3_PIPE_STREAMS=12 ZEROS3_PIPE_WORKERS=2 SIDE='tiny medium' CASES='exe/0/9/50 exe/4673/3/132';order='pin BJ BN BN BJ pin';;
 *) exit 2;;
esac
for arm in $order;do
 case $arm in pin) bin=$1;; BJ) bin=$2;; BN) bin=$3;; esac
 echo "arm=$arm HOLD=${HOLD:-0} NOTRACE=${NOTRACE:-0} AUTH=${AUTH:-0} set=$4"
 [[ $("$bin" -test.list "^$name$") == "$name" ]]
 python3 "$(dirname "$0")/noise.py" "$bin" -test.run "^$name$"
done
