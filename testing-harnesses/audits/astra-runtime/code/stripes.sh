#!/bin/bash
# Isolate duplicate service. A gap is checked to exclude shared chunks.
set -euo pipefail
unset HISTORY2 AUTH PRIME_LONG HOLD ZEROS3_G1_RETIRE_ALL SIDE SAMPLE_RSS FOOTPRINT PROFILE GOMAXPROCS NOTRACE
export PERIOD_US=5000 ZEROS3_WINDOW_CACHE_MIB=0 CASES='exe/4481/3/234' APART=0
case "$3" in
 apart) export APART=1; order='AE XP XP AE';;
 equal) order='XP AE AE XP';;
 profile) export NOTRACE=1 CASES="bulk/8191/4/308"; order='AE XP';;
 hold-apart) export APART=1 HOLD=1 CASES='exe/6073/4/228';order='XP AE AE XP';;
 hold-equal) export HOLD=1 CASES='exe/6073/4/228';order='AE XP XP AE';;
 *) exit 2;;
esac
root=$(mktemp -d "${TMPDIR:?}/profiles.XXXXXX")
for arm in $order;do
 case "$arm" in XP) bin=$1;; AE) bin=$2;; esac
 echo "arm=$arm HOLD=${HOLD:-0} NOTRACE=${NOTRACE:-0} AUTH=0 APART=$APART set=$3"
 [[ $("$bin" -test.list '^TestAstraLab$') == TestAstraLab ]]
 if [[ $3 == profile ]];then
  PROFILE=$root/cpu "$bin" -test.run '^TestAstraLab$'
  go tool pprof -top -nodecount=18 "$bin" "$root/cpu"
  go tool pprof -top -cum -nodecount=24 -ignore 'net/http|internal/poll' "$bin" "$root/cpu"
 else
  python3 "$(dirname "$0")/usage.py" "$bin" -test.run '^TestAstraLab$'
 fi
done
