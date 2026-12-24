#!/bin/bash
# Reuse real source history. Longer cells, reversed case order, no pack
# tracing. Separate fixed-width control for host quota and GC variability.
set -euo pipefail
unset HISTORY2 AUTH PRIME_LONG HOLD ZEROS3_G1_RETIRE_ALL SIDE SAMPLE_RSS FOOTPRINT OBSERVE_XD PROFILE GOMAXPROCS
export PERIOD_US=5000 ZEROS3_WINDOW_CACHE_MIB=0 NOTRACE=1
root=$(mktemp -d "${TMPDIR:?}/rev.XXXXXX")
export VERSIONS=$root
n=0
for ref in e00d657e8dedbd404197c7208f7387682378889b e8287d5713e25b58345e0d5306e30a1994bc1ce7 e89bcfb48c1a97ef43c3c23373cd5dd4ad7fbb90 06e2b9dda38e750dec5eec97804ce12a9b8eb350 f668c49236441474132e17cf0bc7d65d3a42db9d;do
 git show "$ref:zeros3.go" > "$root/$n"
 n=$((n+1))
done
case "$3" in
 quota) export GOMAXPROCS=2 CASES="rev3/2713/4/720 rev4/0/8/144 rev2/1607/3/960";order="AD XP XP AD";;
 repeat) export CASES="rev3/2713/4/720 rev4/0/8/144 rev2/1607/3/960"; order="AD XP XP AD";;
 profile) export CASES='rev2/1607/3/2400';order='XP AD';;
 *) exit 2;;
esac
for arm in $order;do
 case "$arm" in XP) bin=$1;; AD) bin=$2;; esac
 echo "arm=$arm HOLD=0 NOTRACE=1 AUTH=0 set=$3"
 [[ $("$bin" -test.list '^TestAstraLab$') == TestAstraLab ]]
 if [[ $3 == profile ]];then
  PROFILE=$root/cpu "$bin" -test.run '^TestAstraLab$' -test.memprofile "$root/heap" -test.memprofilerate 65536
  go tool pprof -top -nodecount=20 "$bin" "$root/cpu"
  go tool pprof -top -cum -nodecount=18 -ignore 'net/http|internal/poll' "$bin" "$root/cpu"
  go tool pprof -top -alloc_space -nodecount=16 -nodefraction=0 -focus 'authObjReader|authLong|manifestReader|packRunReader|longReader|authOpenServed' "$bin" "$root/heap"
 else
  python3 "$(dirname "$0")/usage.py" "$bin" -test.run '^TestAstraLab$'
 fi
done
