#!/bin/bash
# Native AT control. Active, fully disabled, disjoint and serial groups.
# Held runs change effective pipeline availability with processor count.
set -euo pipefail
unset STRIPES PREVIEW_KIB ZEROS3_CHUNK_CACHE_MIB AUTH PRIME_LONG HOLD NOTRACE ZEROS3_G1_RETIRE_ALL VERSIONS SIDE SAMPLE_RSS FOOTPRINT ZEROS3_WINDOW_CACHE_MIB ZEROS3_PIPE_STREAMS ZEROS3_PIPE_WORKERS GOMAXPROCS
export PERIOD_US=8000
case "$3" in
 streams) export CASES='exe/0/1/17 exe/0/4/48 bulk/0/6/148'; order='AT BE BE AT';;
 serial) export ZEROS3_PIPE_WORKERS=1 SIDE='tiny medium' CASES='exe/0/6/60';order='BE AT AT BE';;
 queued) export ZEROS3_PIPE_STREAMS=16 ZEROS3_PIPE_WORKERS=3 CASES='exe/0/10/70' SIDE='tiny medium';order='AT BE BE AT';;
 disjoint) export ZEROS3_CHUNK_CACHE_MIB=0 STRIPES=1 CASES='exe/4251/3/117 bulk/1613/4/294';order='BE AT AT BE';;
 sampled) export FOOTPRINT=1 SAMPLE_RSS=1 NOTRACE=1 ZEROS3_PIPE_STREAMS=16 ZEROS3_PIPE_WORKERS=3 CASES='exe/0/8/64';order='BE AT AT BE';;
 inactive) export ZEROS3_PIPE_STREAMS=0 CASES='exe/0/4/60 bulk/0/4/152';order='BE AT AT BE';;
 wider) export GOMAXPROCS=4 CASES='exe/0/4/52 bulk/0/4/148';order='BE BF AT AT BF BE';;
 held|held3|held4)
   export ZEROS3_WINDOW_CACHE_MIB=0
   scratch=$(mktemp -d "${TMPDIR:?}/peers.XXXXXX")
   mkdir "$scratch/bin"
   ln -s "$(go env GOROOT)/pkg/tool/linux_amd64/vet" "$scratch/bin/go"
   export GOROOT=$scratch SIDE='tiny medium' GOMAXPROCS=2 CASES='exe/0/6/72 exe/4673/3/104'
   order='AT BE BE AT'
   if [[ $3 == held3 ]];then export GOMAXPROCS=3;order='BE AT AT BE';fi
   if [[ $3 == held4 ]];then export GOMAXPROCS=4 CASES='exe/0/4/72 exe/4673/3/104';order='BF AT BE BE AT BF';fi;;
 *) exit 2;;
esac
# The cohort needs at least two simultaneous pipeline slots. Include it
# only in groups that can grant them. 4 Ps still share the host quota.
if [[ $3 == queued ]];then order='AT BE BF BF BE AT';fi
if [[ $3 == sampled ]];then order='BF BE AT AT BE BF';fi
for arm in $order;do
 case "$arm" in AT) bin=$1;; BE) bin=$2;; BF) bin=$4;; esac
 echo "arm=$arm HOLD=0 NOTRACE=${NOTRACE:-0} AUTH=0 set=$3"
 [[ $("$bin" -test.list '^TestAstraLab$') == TestAstraLab ]]
 python3 "$(dirname "$0")/noise.py" "$bin" -test.run '^TestAstraLab$'
done
