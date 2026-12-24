#!/bin/bash
# Pin A, standalone V+X (VX), and the cumulative series through X.
set -euo pipefail
unset AUTH HISTORY2 HOLD FOOTPRINT NOTRACE PRIME_LONG ZEROS3_XD_PROG_CACHE_MIB VERSIONS SIDE ZEROS3_CHUNK_CACHE_MIB ZEROS3_G1_RETIRE_ALL ZEROS3_WINDOW_CACHE_MIB
export OBSERVE_XD=1
case "$4" in
 noise) export ZEROS3_G1_RETIRE_ALL=1 ZEROS3_WINDOW_CACHE_MIB=0 HOLD=1 CASES="exe/0/1/12 exe/6145/2/32"; order="X XX XX X";;
 ordinary) export CASES='exe/0/1/72 bulk/0/4/112 exe/5117/3/108'; order='A X VX VX X A';;
 compiler) export ZEROS3_G1_RETIRE_ALL=1 ZEROS3_WINDOW_CACHE_MIB=0 HOLD=1 CASES='exe/0/1/12 exe/6145/2/32'; order='VX A X X A VX';;
 shifted) export ZEROS3_G1_RETIRE_ALL=1 CASES='exe/0/1/32 exe/3111/2/80 bulk/3467/1/72'; order='X VX A A VX X';;
 competing) export NOTRACE=1 ZEROS3_G1_RETIRE_ALL=1 SIDE='tiny medium' CASES='exe/0/1/28'; order='A VX X X VX A';;
 memory) export NOTRACE=1 ZEROS3_G1_RETIRE_ALL=1 ZEROS3_WINDOW_CACHE_MIB=0 HOLD=1 FOOTPRINT=1 CASES='exe/0/1/8'; order='VX X A A X VX';;
 held)
  scratch=$(mktemp -d "${TMPDIR:?}/other.XXXXXX")
  mkdir "$scratch/bin"
  ln -s "$(go env GOROOT)/pkg/tool/linux_amd64/cgo" "$scratch/bin/go"
  export GOROOT=$scratch NOTRACE=1 ZEROS3_G1_RETIRE_ALL=1 CASES='exe/0/1/44 exe/2371/3/105'
  order='X A VX VX A X';;
 *) exit 2 ;;
esac
for arm in $order;do
 case "$arm" in A) bin=$1;; VX) bin=$2;; X|XX) bin=$3;; esac
 echo "arm=$arm HOLD=${HOLD:-0} NOTRACE=${NOTRACE:-0} AUTH=0 set=$4"
 [[ $("$bin" -test.list '^TestAstraLab$') == TestAstraLab ]]
 python3 "$(dirname "$0")/usage.py" "$bin" -test.run '^TestAstraLab$'
done
