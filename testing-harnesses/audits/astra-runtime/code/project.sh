#!/bin/bash
# AI vs X. Split residency and latency runs. Clock and bytes include the
# signed local clients. Hold sampling constant within a comparison.
set -euo pipefail
unset HISTORY2 AUTH PRIME_LONG HOLD NOTRACE ZEROS3_G1_RETIRE_ALL VERSIONS SIDE SAMPLE_RSS FOOTPRINT
export OBSERVE_WIN=1 PERIOD_US=5000 ZEROS3_WINDOW_CACHE_MIB=0 OBSERVE_XD=1
case "$3" in
 history) export HISTORY2=1 AUTH=1 CASES='hist2/3473/3/192 hist3/2093/1/128 hist4/0/3/120'; order='XP AI AI XP';;
 pressure) export AUTH=1 HISTORY2=1 CASES='hist2/3171/12/336 hist4/0/5/192';order='AI XP XP AI';;
 sampled) export AUTH=1 HISTORY2=1 SAMPLE_RSS=1 NOTRACE=1 FOOTPRINT=1 CASES='hist2/3473/10/264 hist4/0/3/132';order='XP AI AI XP';;
 offered) export AUTH=1 SIDE="tiny medium" CASES='hist2/1845/4/300 hist4/0/2/244';order='AI XP XP AI';;
 trace)
    export VERSIONS=$(mktemp -d "${TMPDIR:?}/credit.XXXXXX")
    n=0
    for ref in e00d657e8dedbd404197c7208f7387682378889b e8287d5713e25b58345e0d5306e30a1994bc1ce7 e89bcfb48c1a97ef43c3c23373cd5dd4ad7fbb90 06e2b9dda38e750dec5eec97804ce12a9b8eb350 f668c49236441474132e17cf0bc7d65d3a42db9d;do
       git show "$ref:zeros3.go" > "$VERSIONS/$n"
       n=$((n+1))
    done
    export CASES='rev2/1607/3/112 rev4/0/8/80 rev3/2713/4/144'
    order='XP AI AI XP';;
 held)
    root=$(mktemp -d "${TMPDIR:?}/hold.XXXXXX")
    mkdir "$root/bin"
    ln -s "$(go env GOROOT)/pkg/tool/linux_amd64/asm" "$root/bin/go"
    export GOROOT=$root AUTH=1 HISTORY2=1 CASES='hist3/3691/4/226 exe/0/3/144'
    order='AI XP XP AI';;
 *) exit 2;;
esac
for arm in $order;do
 case "$arm" in XP) bin=$1;; AI) bin=$2;; esac
 echo "arm=$arm HOLD=${HOLD:-0} NOTRACE=${NOTRACE:-0} AUTH=${AUTH:-0} set=$3"
 [[ $("$bin" -test.list '^TestAstraLab$') == TestAstraLab ]]
 python3 "$(dirname "$0")/usage.py" "$bin" -test.run '^TestAstraLab$'
done
