#!/bin/bash
# Large unaligned signed requests. Normal control, warm and tight cache,
# competing small requests, held-out binary and a footprint pass.
set -euo pipefail
unset HISTORY2 AUTH PRIME_LONG HOLD NOTRACE ZEROS3_G1_RETIRE_ALL VERSIONS SIDE SAMPLE_RSS FOOTPRINT ZEROS3_WINDOW_CACHE_MIB ZEROS3_PIPE_STREAMS
export PERIOD_US=5000 OBSERVE_WIN=1 OBSERVE_XD=1 ZEROS3_G1_RETIRE_ALL=1
case "$3" in
 ordinary) unset ZEROS3_G1_RETIRE_ALL; export CASES='exe/2707/3/128 bulk/1537/1/108';order='XP AF AF XP';;
 tight) export ZEROS3_WINDOW_CACHE_MIB=8 CASES='exe/3111/2/112 bulk/1537/3/96'; order='AF XP XP AF';;
 roomy) export CASES='exe/3111/2/112 exe/5107/1/64 bulk/1537/3/96'; order='XP AF AF XP';;
 mixed) export ZEROS3_WINDOW_CACHE_MIB=12 SIDE='tiny medium' CASES='exe/3027/2/128'; order='XP AF AF XP';;
 sampled) export SAMPLE_RSS=1 FOOTPRINT=1 ZEROS3_WINDOW_CACHE_MIB=12 CASES='exe/3111/2/84 bulk/1537/3/96';order='AF XP XP AF';;
 held)
  d=$(mktemp -d "${TMPDIR:?}/held.XXXXXX")
  mkdir "$d/bin"
  ln -s "$(go env GOROOT)/pkg/tool/linux_amd64/cover" "$d/bin/go"
  export GOROOT=$d NOTRACE=1 CASES='exe/2297/2/100 exe/1553/1/112'
  order='AF XP XP AF';;
 *) exit 2;;
esac
for arm in $order;do
 case "$arm" in XP) bin=$1;; AF) bin=$2;; esac
 echo "arm=$arm HOLD=${HOLD:-0} NOTRACE=${NOTRACE:-0} AUTH=0 set=$3"
 [[ $("$bin" -test.list '^TestAstraLab$') == TestAstraLab ]]
 python3 "$(dirname "$0")/usage.py" "$bin" -test.run '^TestAstraLab$'
done
