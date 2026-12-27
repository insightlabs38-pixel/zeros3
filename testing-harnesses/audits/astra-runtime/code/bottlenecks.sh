#!/bin/bash
# Profile the actual BO executables. CPU sampling starts after reopen.
# Allocation sampling includes setup. Restrict its view to serving stacks.
# Never combine instrumented measurements with timed repetitions.
set -euo pipefail
unset STRIPES PREVIEW_KIB ZEROS3_CHUNK_CACHE_MIB AUTH PRIME_LONG HOLD ZEROS3_G1_RETIRE_ALL VERSIONS SIDE SAMPLE_RSS FOOTPRINT ZEROS3_WINDOW_CACHE_MIB ZEROS3_PIPE_STREAMS ZEROS3_PIPE_WORKERS GOMAXPROCS HISTORY2 PROFILE RUN_KIB ZEROS3_XD_PROG_CACHE_MIB OBSERVE_WIN OBSERVE_XD OBSERVE_LONG
export NOTRACE=1 PERIOD_US=8000
d=$(mktemp -d "${TMPDIR:?}/serve.XXXXXX")
test=TestAstraLab
case "$4" in
 compressed) test=TestAstraLayout;export ZEROS3_PIPE_STREAMS=16 ZEROS3_PIPE_WORKERS=3 CASES='exe/0/10/111';order='BN BJ';;
 retired) export ZEROS3_G1_RETIRE_ALL=1 HOLD=1 ZEROS3_WINDOW_CACHE_MIB=24 CASES='exe/4177/3/259';order='pin BJ';;
 history) export AUTH=1 HISTORY2=1 ZEROS3_WINDOW_CACHE_MIB=0 CASES='hist2/3473/3/1152';order='BJ pin';;
 source)
   export VERSIONS=$d ZEROS3_WINDOW_CACHE_MIB=0 CASES='rev3/2713/4/1280'
   i=0
   for ref in e00d657e8dedbd404197c7208f7387682378889b e8287d5713e25b58345e0d5306e30a1994bc1ce7 e89bcfb48c1a97ef43c3c23373cd5dd4ad7fbb90 06e2b9dda38e750dec5eec97804ce12a9b8eb350 f668c49236441474132e17cf0bc7d65d3a42db9d;do
    git show "$ref:zeros3.go" > "$d/$i"
    i=$((i+1))
   done
   order='pin BJ';;
 *) exit 2;;
esac
for arm in $order;do
 case $arm in pin) bin=$1;; BJ) bin=$2;; BN) bin=$3;; esac
 echo "arm=$arm set=$4 driver=$test"
 [[ $("$bin" -test.list "^$test$") == "$test" ]]
 PROFILE="$d/$arm.cpu" "$bin" -test.run "^$test$" -test.memprofile "$d/$arm.heap" -test.memprofilerate 65536
 go tool pprof -top -nodecount=20 "$bin" "$d/$arm.cpu"
 go tool pprof -top -cum -nodecount=24 -nodefraction=0 -show='^zeros3\.' "$bin" "$d/$arm.cpu"
 go tool pprof -top -alloc_space -nodecount=18 -nodefraction=0 -focus='authObjReader|authLong|manifestReader|packRunReader|longReader|authOpenServed|pipeReader|serveObject' "$bin" "$d/$arm.heap"
done
