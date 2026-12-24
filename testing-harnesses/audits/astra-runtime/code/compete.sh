#!/bin/bash
# V direct frame table, W grouped history on V, X per-piece raw execution on V.
set -euo pipefail
unset AUTH HOLD FOOTPRINT VERSIONS HISTORY2 PRIME_LONG SIDE ZEROS3_XD_PROG_CACHE_MIB
export NOTRACE=1 OBSERVE_XD=1 ZEROS3_WINDOW_CACHE_MIB=0 ZEROS3_G1_RETIRE_ALL=1
case "$4" in
 full) export HOLD=1 CASES='exe/0/1/14'; order='V W X X W V';;
 large) export HOLD=1 ZEROS3_XD_PROG_CACHE_MIB=64 CASES='exe/0/1/14'; order='W X V V X W';;
 space) export HOLD=1 FOOTPRINT=1 CASES='exe/0/1/8'; order='X V W W V X';;
 typical) export CASES='exe/0/1/40 exe/3111/2/100'; order='V X W W X V';;
 diverse) export HOLD=1 CASES='exe/6145/2/40' SIDE='tiny medium'; order='W V X X V W';;
 held)
  store=$(mktemp -d "${TMPDIR:?}/held.XXXXXX")
  mkdir "$store/bin"
  ln -s "$(go env GOROOT)/pkg/tool/linux_amd64/asm" "$store/bin/go"
  export GOROOT=$store CASES='exe/0/1/48 exe/1961/3/102'
  order='X W V V W X';;
 *) exit 2;;
esac
for arm in $order;do
 case "$arm" in V) bin=$1;; W) bin=$2;; X) bin=$3;; esac
 echo "arm=$arm HOLD=${HOLD:-0} NOTRACE=1 AUTH=0 set=$4"
 [[ $("$bin" -test.list '^TestAstraLab$') == TestAstraLab ]]
 "$bin" -test.run '^TestAstraLab$'
done
