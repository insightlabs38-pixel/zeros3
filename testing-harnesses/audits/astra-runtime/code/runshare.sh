#!/bin/bash
# Comparing XP and AE. Observed bytes are per run after joining.
set -euo pipefail
unset HISTORY2 AUTH PRIME_LONG HOLD NOTRACE ZEROS3_G1_RETIRE_ALL VERSIONS SIDE SAMPLE_RSS FOOTPRINT ZEROS3_WINDOW_CACHE_MIB ZEROS3_PIPE_STREAMS
export PERIOD_US=5000 OBSERVE_WIN=1
case "$3" in
 hot) export CASES='bulk/0/4/176 exe/0/3/120 exe/5117/3/144'; order='XP AE AE XP';;
 bypass) export ZEROS3_WINDOW_CACHE_MIB=0 CASES='bulk/0/4/192 bulk/0/10/240 exe/0/5/125'; order='AE XP XP AE';;
 fifo) export ZEROS3_WINDOW_CACHE_MIB=0 ZEROS3_PIPE_STREAMS=4 CASES='bulk/0/4/164 exe/0/4/144'; order='XP AE AE XP';;
 idle) export NOTRACE=1 CASES='exe/0/1/106 exe/2047/3/180'; order='AE XP XP AE';;
 sampled) export ZEROS3_WINDOW_CACHE_MIB=0 SAMPLE_RSS=1 FOOTPRINT=1 CASES='bulk/0/10/190 exe/0/5/90';order='XP AE AE XP';;
 offered) export SIDE="tiny medium" CASES="bulk/0/4/128 exe/0/3/110"; order='AE XP XP AE';;
 held)
  d=$(mktemp -d "${TMPDIR:?}/held.XXXXXX")
  mkdir "$d/bin"
  ln -s "$(go env GOROOT)/pkg/tool/linux_amd64/asm" "$d/bin/go"
  export GOROOT=$d CASES='exe/0/4/224 exe/4181/6/228'
  order='XP AE AE XP';;
 *) exit 2;;
esac
for arm in $order;do
 case "$arm" in XP) bin=$1;; AE) bin=$2;; esac
 echo "arm=$arm HOLD=${HOLD:-0} NOTRACE=${NOTRACE:-0} AUTH=0 set=$3"
 [[ $("$bin" -test.list '^TestAstraLab$') == TestAstraLab ]]
 python3 "$(dirname "$0")/usage.py" "$bin" -test.run '^TestAstraLab$'
done
