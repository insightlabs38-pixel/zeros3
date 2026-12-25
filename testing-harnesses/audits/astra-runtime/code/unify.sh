#!/bin/bash
# Ranges after verified whole reads. CN ordinary, AM standalone
# fragments, AS ordinary spans with small private frame edges.
set -euo pipefail
unset HISTORY2 AUTH PRIME_LONG HOLD NOTRACE VERSIONS SIDE SAMPLE_RSS FOOTPRINT ZEROS3_XD_PROG_CACHE_MIB GOMAXPROCS
export ZEROS3_G1_RETIRE_ALL=1 OBSERVE_WIN=1 OBSERVE_XD=1 PERIOD_US=5000 ZEROS3_WINDOW_CACHE_MIB=24
case "$4" in
 compiler) export HOLD=1 CASES='exe/0/3/52 exe/4177/3/222 exe/0/1/25';order='CN AS AM AM AS CN';;
 tight) export HOLD=1 ZEROS3_WINDOW_CACHE_MIB=12 CASES='exe/0/2/36 exe/2195/2/224 exe/0/2/26';order='AS AM CN CN AM AS';;
 mixed) export GOMAXPROCS=2 SIDE='tiny medium' ZEROS3_WINDOW_CACHE_MIB=16 CASES='exe/0/3/94 exe/2023/2/356';order='AM CN AS AS CN AM';;
 sampled) export HOLD=1 SAMPLE_RSS=1 FOOTPRINT=1 NOTRACE=1 CASES='exe/0/7/54 exe/3275/4/164';order='AM AS CN CN AS AM';;
 held)
  scratch=$(mktemp -d "${TMPDIR:?}/spans.XXXXXX")
  mkdir "$scratch/bin"
  ln -s "$(go env GOROOT)/pkg/tool/linux_amd64/vet" "$scratch/bin/go"
  export GOROOT=$scratch SIDE='tiny medium' PERIOD_US=3000 ZEROS3_WINDOW_CACHE_MIB=16 CASES='exe/0/1/24 exe/3913/2/446'
  order='CN AM AS MX CX SX SX CX MX AS AM CN';;
 *) exit 2;;
esac
for arm in $order;do
 case "$arm" in CN|CX) bin=$1;; AM|MX) bin=$2;; AS|SX) bin=$3;; esac
 echo "arm=$arm HOLD=${HOLD:-0} NOTRACE=${NOTRACE:-0} AUTH=0 set=$4"
 [[ $("$bin" -test.list '^TestAstraLab$') == TestAstraLab ]]
 python3 "$(dirname "$0")/usage.py" "$bin" -test.run '^TestAstraLab$'
done
