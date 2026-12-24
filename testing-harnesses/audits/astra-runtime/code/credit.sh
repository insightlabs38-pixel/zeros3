#!/bin/bash
# AD vs X. Split residency and latency runs. Clock and bytes include the
# signed local clients. Hold sampling constant within a comparison.
set -euo pipefail
unset HISTORY2 AUTH PRIME_LONG HOLD NOTRACE ZEROS3_G1_RETIRE_ALL VERSIONS SIDE SAMPLE_RSS FOOTPRINT
export PERIOD_US=5000 ZEROS3_WINDOW_CACHE_MIB=0 OBSERVE_XD=1
case "$3" in
 history) export HISTORY2=1 AUTH=1 CASES='hist2/3473/3/192 hist3/2093/1/128 hist4/0/3/120'; order='XP AD AD XP';;
 pressure) export ZEROS3_G1_RETIRE_ALL=1 HOLD=1 CASES='exe/0/10/30 exe/6145/16/96'; order='AD XP XP AD';;
 sampled) export ZEROS3_G1_RETIRE_ALL=1 SAMPLE_RSS=1 NOTRACE=1 FOOTPRINT=1 HOLD=1 CASES='exe/0/10/20 exe/6145/16/80'; order='XP AD AD XP';;
 offered) export ZEROS3_G1_RETIRE_ALL=1 HOLD=1 NOTRACE=1 SIDE='tiny medium' CASES='exe/6145/2/48 exe/0/1/18'; order='AD XP XP AD';;
 trace)
    export VERSIONS=$(mktemp -d "${TMPDIR:?}/credit.XXXXXX")
    n=0
    for ref in e00d657e8dedbd404197c7208f7387682378889b e8287d5713e25b58345e0d5306e30a1994bc1ce7 e89bcfb48c1a97ef43c3c23373cd5dd4ad7fbb90 06e2b9dda38e750dec5eec97804ce12a9b8eb350 f668c49236441474132e17cf0bc7d65d3a42db9d;do
       git show "$ref:zeros3.go" > "$VERSIONS/$n"
       n=$((n+1))
    done
    export CASES='rev2/1607/3/112 rev4/0/8/80 rev3/2713/4/144'
    order='XP AD AD XP';;
 held)
    root=$(mktemp -d "${TMPDIR:?}/hold.XXXXXX")
    mkdir "$root/bin"
    ln -s "$(go env GOROOT)/pkg/tool/linux_amd64/link" "$root/bin/go"
    export GOROOT=$root ZEROS3_G1_RETIRE_ALL=1 CASES='exe/0/3/72 exe/4111/8/144'
    order='AD XP XP AD';;
 *) exit 2;;
esac
for arm in $order;do
 case "$arm" in XP) bin=$1;; AD) bin=$2;; esac
 echo "arm=$arm HOLD=${HOLD:-0} NOTRACE=${NOTRACE:-0} AUTH=${AUTH:-0} set=$3"
 [[ $("$bin" -test.list '^TestAstraLab$') == TestAstraLab ]]
 python3 "$(dirname "$0")/usage.py" "$bin" -test.run '^TestAstraLab$'
done
