#!/bin/bash
# Actual committed delta ranges and short foreground requests alongside
# ordinary concurrent GETs. The scrub cost includes the final pass.
set -euo pipefail
unset HISTORY2 AUTH PRIME_LONG HOLD NOTRACE ZEROS3_G1_RETIRE_ALL VERSIONS SIDE SAMPLE_RSS FOOTPRINT ZEROS3_WINDOW_CACHE_MIB ZEROS3_PIPE_STREAMS GOMAXPROCS
export PERIOD_US=16000 HISTORY2=1 AUTH=1 SIDE='long-hist2 tiny' OBSERVE_WIN=1 OBSERVE_XD=1
case "$4" in
 coexisting) export CASES='bulk/0/4/196 exe/0/3/120' ;order='XP CN AD AD CN XP';;
 maintenance) export CASES='bulk/0/4/116+scrub' SAMPLE_RSS=1 FOOTPRINT=1;order='CN AD XP XP AD CN';;
 alternate)
    root=$(mktemp -d "${TMPDIR:?}/other.XXXXXX")
    mkdir "$root/bin"
    ln -s "$(go env GOROOT)/pkg/tool/linux_amd64/vet" "$root/bin/go"
    export GOROOT=$root CASES='exe/0/4/200 exe/4673/3/186' NOTRACE=1
    order='AD CN CN AD';;
 *) exit 2;;
esac
for arm in $order;do
 case $arm in XP) bin=$1;; AD) bin=$2;; CN) bin=$3;; esac
 echo "arm=$arm HOLD=0 NOTRACE=${NOTRACE:-0} AUTH=1 set=$4"
 [[ $("$bin" -test.list '^TestAstraLab$') == TestAstraLab ]]
 python3 "$(dirname "$0")/usage.py" "$bin" -test.run '^TestAstraLab$'
done
