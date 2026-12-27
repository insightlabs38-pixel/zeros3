#!/bin/bash
# BJ and BR on two non-overlapping source histories. A known direct
# projection, ordinary reads and retired literals should remain inactive.
set -euo pipefail
unset AUTH HISTORY2 HOLD PRIME_LONG NOTRACE ZEROS3_G1_RETIRE_ALL SIDE SAMPLE_RSS FOOTPRINT PROFILE VERSIONS ZEROS3_WINDOW_CACHE_MIB ZEROS3_XD_PROG_CACHE_MIB ZEROS3_CHUNK_CACHE_MIB GOMAXPROCS
export PERIOD_US=8000 OBSERVE_XD=1 ZEROS3_WINDOW_CACHE_MIB=0
source_set() {
 export VERSIONS=$(mktemp -d "${TMPDIR:?}/splice.XXXXXX")
 local i=0 ref
 for ref in "$@";do
  git merge-base --is-ancestor "$ref" f668c49236441474132e17cf0bc7d65d3a42db9d
  git show "$ref:zeros3.go" > "$VERSIONS/$i"
  i=$((i+1))
 done
}
case $3 in
 real|mixed|sampled|profile)
  source_set e00d657e8dedbd404197c7208f7387682378889b e8287d5713e25b58345e0d5306e30a1994bc1ce7 e89bcfb48c1a97ef43c3c23373cd5dd4ad7fbb90 06e2b9dda38e750dec5eec97804ce12a9b8eb350 f668c49236441474132e17cf0bc7d65d3a42db9d
  case $3 in
   real) export CASES='rev2/1607/3/687 rev3/2713/4/880 rev4/0/4/366';order='BJ BR BR BJ';;
   mixed) export GOMAXPROCS=2 SIDE='tiny medium' NOTRACE=1 CASES='rev4/0/5/363 rev3/2713/4/872';order='BR BJ BJ BR';;
   sampled) export SAMPLE_RSS=1 FOOTPRINT=1 NOTRACE=1 CASES='rev3/2713/8/830 rev4/0/8/430';order='BR BJ BJ BR';;
   profile) export NOTRACE=1 CASES='rev3/2713/4/1280';order='BR';;
  esac;;
 held)
  source_set fc1a496d06673a74e30e416080564265a8f535bd 20891c8615d0d34648d9c68066ae5d8be3630748 a3df65cdce4315d18bbc6b88f3b425b3b87b1993 dc779d26625f2025022e3549c79790f19dcf935c eaada4963774dcefad7ea9a393ce43a131dc83b6
  export CASES='rev2/1837/1/622 rev3/2491/3/801 rev4/0/5/298'
  order='BJ BR BR BJ';;
 history) export AUTH=1 HISTORY2=1 CASES='hist2/3473/3/720 hist4/0/3/311 bulk/0/4/202';order='BR BJ BJ BR';;
 retired) export ZEROS3_G1_RETIRE_ALL=1 CASES='exe/2023/2/120';order='BJ BR BR BJ';;
 *) exit 2;;
esac
for arm in $order;do
 case $arm in BJ) bin=$1;; BR) bin=$2;;esac
 echo "arm=$arm set=$3 NOTRACE=${NOTRACE:-0} AUTH=${AUTH:-0} HOLD=0"
 [[ $("$bin" -test.list '^TestAstraLab$') == TestAstraLab ]]
 if [[ $3 == profile ]];then
  PROFILE="$VERSIONS/cpu" "$bin" -test.run '^TestAstraLab$' -test.memprofile "$VERSIONS/heap" -test.memprofilerate 65536
  go tool pprof -top -nodecount=20 "$bin" "$VERSIONS/cpu"
  go tool pprof -top -cum -nodecount=24 -nodefraction=0 -show='^zeros3\.' "$bin" "$VERSIONS/cpu"
  go tool pprof -top -alloc_space -nodecount=18 -nodefraction=0 -focus='authObjReader|authLong|manifestReader|packRunReader|longReader|authOpenServed|pipeReader|serveObject' "$bin" "$VERSIONS/heap"
 else
  python3 "$(dirname "$0")/noise.py" "$bin" -test.run '^TestAstraLab$'
 fi
done
