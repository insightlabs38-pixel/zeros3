#!/bin/bash
# Q vs AA in serial and mixed dispatch. No overlap with the pipe batch trial.
set -euo pipefail
unset AUTH HISTORY2 SIDE HOLD NOTRACE FOOTPRINT PRIME_LONG VERSIONS ZEROS3_G1_RETIRE_ALL ZEROS3_PIPE_WORKERS ZEROS3_WINDOW_CACHE_MIB ZEROS3_CHUNK_CACHE_MIB
case "$3" in
 single) export ZEROS3_PIPE_WORKERS=1 CASES='bulk/0/1/100 exe/0/1/72 exe/5679/1/120'; order='AA Q Q AA';;
 mixed) export CASES='exe/0/3/96 bulk/0/4/128 exe/2173/2/120'; order='Q AA AA Q';;
 bypass) export ZEROS3_PIPE_WORKERS=1 ZEROS3_WINDOW_CACHE_MIB=0 ZEROS3_CHUNK_CACHE_MIB=0 NOTRACE=1 CASES='bulk/5371/1/120 exe/0/1/72'; order='Q AA AA Q';;
 busy) export SIDE='tiny medium' CASES='exe/0/3/80'; order='AA Q Q AA';;
 held) export ZEROS3_PIPE_WORKERS=1 HOLD=1 CASES='exe/0/1/44 exe/8017/2/72'; order='AA Q Q AA';;
 *) exit 2 ;;
esac
for arm in $order;do
 case "$arm" in Q) bin=$1;; AA) bin=$2;; esac
 echo "arm=$arm HOLD=${HOLD:-0} NOTRACE=${NOTRACE:-0} AUTH=0 set=$3"
 [[ $("$bin" -test.list '^TestAstraLab$') == TestAstraLab ]]
 "$bin" -test.run '^TestAstraLab$'
done
