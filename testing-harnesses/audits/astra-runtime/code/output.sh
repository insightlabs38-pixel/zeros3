#!/bin/bash
# CN and AL. Signed serving from identical object histories, separate
# opportunity, bypass, contention, sampling and held workloads.
set -euo pipefail
unset SAMPLE_RSS AUTH HISTORY2 HOLD FOOTPRINT PRIME_LONG SIDE VERSIONS ZEROS3_CHUNK_CACHE_MIB ZEROS3_PACK_WINDOWS NOTRACE
export OBSERVE_WIN=1 OBSERVE_XD=1 ZEROS3_G1_RETIRE_ALL=1 ZEROS3_WINDOW_CACHE_MIB=32 PERIOD_US=5000
case "$3" in
 retired) export HOLD=1 CASES='exe/0/1/27 exe/0/4/48';order='CN AL AL CN';;
 overlap) export CASES='exe/0/3/68 exe/2977/2/124 exe/0/1/56';order='AL CN CN AL';;
 limited) export ZEROS3_WINDOW_CACHE_MIB=12 HOLD=1 SIDE='tiny medium' CASES='exe/0/2/44';order='CN AL AL CN';;
 sampled) export HOLD=1 SAMPLE_RSS=1 NOTRACE=1 FOOTPRINT=1 CASES='exe/0/1/20 exe/0/7/56';order='AL CN CN AL';;
 native) unset ZEROS3_G1_RETIRE_ALL;export CASES='exe/0/3/168 bulk/0/3/148';order='CN AL AL CN';;
 held)
  scratch=$(mktemp -d "${TMPDIR:?}/literal.XXXXXX")
  mkdir "$scratch/bin"
  ln -s "$(go env GOROOT)/pkg/tool/linux_amd64/vet" "$scratch/bin/go"
  export GOROOT=$scratch ZEROS3_WINDOW_CACHE_MIB=16 SIDE='tiny medium' PERIOD_US=3000 CASES='exe/0/1/94 exe/3913/2/96'
  order='AL CN CN AL';;
 *) exit 2 ;;
esac
for arm in $order;do
 case "$arm" in CN) bin=$1;; AL) bin=$2;; esac
 echo "arm=$arm HOLD=${HOLD:-0} NOTRACE=${NOTRACE:-0} AUTH=0 set=$3"
 [[ $("$bin" -test.list '^TestAstraLab$') == TestAstraLab ]]
 python3 "$(dirname "$0")/usage.py" "$bin" -test.run '^TestAstraLab$'
done
