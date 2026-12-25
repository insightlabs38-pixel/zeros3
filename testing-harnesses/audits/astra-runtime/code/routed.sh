#!/bin/bash
# AP vs CN after composing, standard cache and signed bytes. Duplicated
# positions use the identical binaries. Keep one case per long trace.
set -euo pipefail
unset HISTORY2 AUTH PRIME_LONG HOLD NOTRACE ZEROS3_G1_RETIRE_ALL VERSIONS SIDE SAMPLE_RSS FOOTPRINT ZEROS3_WINDOW_CACHE_MIB GOMAXPROCS
export OBSERVE_WIN=1 PERIOD_US=4000 OBSERVE_XD=1
case "$3" in
 combined) export HISTORY2=1 AUTH=1 SIDE='tiny medium' CASES='hist2/3301/7/464 hist4/0/4/288'; order='AP CN CN AP';;
 mixed) export HISTORY2=1 AUTH=1 SIDE='long-hist2 tiny' CASES='bulk/0/4/228'; order='CN AP AP CN';;
 source|limited)
    export VERSIONS=$(mktemp -d "${TMPDIR:?}/project.XXXXXX")
    n=0
    for ref in e00d657e8dedbd404197c7208f7387682378889b e8287d5713e25b58345e0d5306e30a1994bc1ce7 e89bcfb48c1a97ef43c3c23373cd5dd4ad7fbb90 06e2b9dda38e750dec5eec97804ce12a9b8eb350 f668c49236441474132e17cf0bc7d65d3a42db9d;do
       git show "$ref:zeros3.go" > "$VERSIONS/$n"
       n=$((n+1))
    done
    export CASES='rev3/2713/4/960' ZEROS3_WINDOW_CACHE_MIB=0
    order='CN AP AX CX CX AX AP CN'
    if [[ $3 == limited ]];then export GOMAXPROCS=2;order='AP CN CN AP';fi;;
 *) exit 2 ;;
esac
for arm in $order;do
 case "$arm" in CN|CX) bin=$1;; AP|AX) bin=$2;; esac
 echo "arm=$arm HOLD=0 NOTRACE=0 AUTH=${AUTH:-0} set=$3"
 [[ $("$bin" -test.list '^TestAstraLab$') == TestAstraLab ]]
 python3 "$(dirname "$0")/usage.py" "$bin" -test.run '^TestAstraLab$'
done
