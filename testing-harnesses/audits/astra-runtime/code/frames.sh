#!/bin/bash
# Matched overlays. Both the deliberately retired path and natural deltas.
set -euo pipefail
unset ZEROS3_G1_RETIRE_ALL AUTH HISTORY2 SIDE HOLD NOTRACE FOOTPRINT PRIME_LONG ZEROS3_XD_PROG_CACHE_MIB
export OBSERVE_XD=1
case "$3" in
 retired)
  export ZEROS3_G1_RETIRE_ALL=1 CASES='exe/3111/2/96 exe/5107/1/48 bulk/1537/3/96'
  order='H J J H' ;;
 normal)
  export AUTH=1 CASES='hist1/331/1/160 hist3/1075/3/128 hist4/0/1/96 bulk/0/1/72'
  order='J H H J' ;;
 hold)
  lab=$(mktemp -d "${TMPDIR:?}/j.XXXXXX")
  mkdir "$lab/bin"
  ln -s "$(go env GOROOT)/pkg/tool/linux_amd64/cover" "$lab/bin/go"
  export GOROOT=$lab ZEROS3_G1_RETIRE_ALL=1 NOTRACE=1
  export CASES='exe/81/2/160 exe/2227/3/144 exe/0/1/72'
  order='H J J H' ;;
 *) exit 2 ;;
esac
for arm in $order; do
 case "$arm" in H) bin=$1;; J) bin=$2;; esac
 echo "arm=$arm HOLD=0 NOTRACE=${NOTRACE:-0} AUTH=${AUTH:-0} set=$3"
 "$bin" -test.run '^TestAstraLab$'
done
