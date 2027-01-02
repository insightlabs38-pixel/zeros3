#!/bin/bash
# CF (no progress pacing), EP and duplicate A (pacing), EU (pacing
# plus bounded worker storage). Keep timed and sampled runs separate.
set -euo pipefail
unset BURSTS STRIPES PREVIEW_KIB ZEROS3_CHUNK_CACHE_MIB AUTH PRIME_LONG HOLD NOTRACE ZEROS3_G1_RETIRE_ALL VERSIONS SIDE SAMPLE_RSS FOOTPRINT ZEROS3_PIPE_STREAMS ZEROS3_PIPE_WORKERS GOMAXPROCS PROFILE RUN_KIB OBSERVE_WIN OBSERVE_LONG ZEROS3_PIPE_INFLIGHT_MIB ZEROS3_PIPE_MIN_MIB ZEROS3_PIPE_RUN_KIB
export PERIOD_US=40000 ZEROS3_WINDOW_CACHE_MIB=0
case "$4" in
 full) export NOTRACE=1 CASES='exe/0/1/49 exe/0/7/65'
   order='EP CF A EU CF EU EP A EU A CF EP A EP EU CF';;
 disconnect) export PREVIEW_KIB=1171 ZEROS3_CHUNK_CACHE_MIB=0 CASES='exe/0/1/73 exe/1171/1/73'
   order='EU A CF EP EP CF A EU';;
 sampled|wide)
   export SAMPLE_RSS=1 FOOTPRINT=1 NOTRACE=1 CASES='exe/0/1/37 exe/0/7/73'
   order='CF EP EU EP EU CF EU CF EP'
   if [[ $4 == wide ]];then export ZEROS3_PIPE_STREAMS=4 CASES='exe/0/4/65 bulk/0/4/51';fi;;
 held)
   d=$(mktemp -d "${TMPDIR:?}/ring.XXXXXX")
   mkdir "$d/bin"
   ln -s "$(go env GOROOT)/pkg/tool/linux_amd64/vet" "$d/bin/go"
   export NOTRACE=1 GOROOT=$d CASES='exe/0/1/47 exe/4673/3/81'
   order='A EU EP CF CF EP EU A';;
 *) exit 2;;
esac
i=0
for arm in $order;do
 i=$((i+1))
 if ((i<=${SKIP_DONE:-0}));then continue;fi
 case $arm in CF) bin=$1;; EP|A) bin=$2;; EU) bin=$3;; esac
 [[ $("$bin" -test.list '^TestAstraLab$') == TestAstraLab ]]
 echo "arm=$arm HOLD=0 NOTRACE=${NOTRACE:-0} AUTH=0 set=$4"
 python3 "$(dirname "$0")/noise.py" "$bin" -test.run '^TestAstraLab$'
done
