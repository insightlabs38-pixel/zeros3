#!/bin/bash
# Each signed process isolates a single reconstruction topology.
set -euo pipefail
unset HOLD PRIME_LONG HISTORY2 AUTH VERSIONS ZEROS3_G1_RETIRE_ALL SIDE SAMPLE_RSS FOOTPRINT PROFILE ZEROS3_WINDOW_CACHE_MIB ZEROS3_XD_PROG_CACHE_MIB GOMAXPROCS
export OBSERVE_WIN=1 OBSERVE_XD=1 NOTRACE=1 PERIOD_US=8000
case "$2" in
 history) export AUTH=1 HISTORY2=1 ZEROS3_WINDOW_CACHE_MIB=0 CASES='hist2/3473/3/64 hist3/1807/2/64 hist4/0/2/42';;
 source)
   export VERSIONS=$(mktemp -d "${TMPDIR:?}/source.XXXXXX") ZEROS3_WINDOW_CACHE_MIB=0 CASES='rev2/1607/3/91 rev3/2713/4/106 rev4/0/4/74'
   i=0
   for ref in e00d657e8dedbd404197c7208f7387682378889b e8287d5713e25b58345e0d5306e30a1994bc1ce7 e89bcfb48c1a97ef43c3c23373cd5dd4ad7fbb90 06e2b9dda38e750dec5eec97804ce12a9b8eb350 f668c49236441474132e17cf0bc7d65d3a42db9d;do
    git show "$ref:zeros3.go" > "$VERSIONS/$i"
    i=$((i+1))
   done;;
 ordinary) export CASES='exe/0/1/12 bulk/0/2/20';;
 retired) export ZEROS3_G1_RETIRE_ALL=1 CASES='exe/0/1/1 exe/0/1/29 exe/2023/2/76';;
 compiler) export ZEROS3_G1_RETIRE_ALL=1 HOLD=1 ZEROS3_WINDOW_CACHE_MIB=24 CASES='exe/0/1/1 exe/0/3/23 exe/4177/3/87';;
 uncached) export ZEROS3_G1_RETIRE_ALL=1 HOLD=1 ZEROS3_WINDOW_CACHE_MIB=0 CASES='exe/0/3/27 exe/4177/3/76';;
 held)
   d=$(mktemp -d "${TMPDIR:?}/vet.XXXXXX")
   mkdir "$d/bin"
   ln -s "$(go env GOROOT)/pkg/tool/linux_amd64/vet" "$d/bin/go"
   export ZEROS3_G1_RETIRE_ALL=1 GOROOT="$d" ZEROS3_WINDOW_CACHE_MIB=16 CASES='exe/0/1/1 exe/0/1/21 exe/3913/2/53 exe/56/3/400';;
 *) exit 2;;
esac
echo "arm=BQ set=$2 HOLD=${HOLD:-0} NOTRACE=1 AUTH=${AUTH:-0}"
[[ $("$1" -test.list '^TestAstraLab$') == TestAstraLab ]]
"$1" -test.run '^TestAstraLab$'
