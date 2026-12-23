#!/bin/bash
# Compare H (fixed at open), S (forced serial), I (drain and resume).
set -euo pipefail
unset ZEROS3_PIPE_WORKERS ZEROS3_WINDOW_CACHE_MIB ZEROS3_CHUNK_CACHE_MIB HOLD AUTH SIDE NOTRACE FOOTPRINT OBSERVE_XD ZEROS3_G1_RETIRE_ALL
case "$3" in
 overlap)
  export SIDE='tiny medium' CASES='bulk/0/1/112 exe/0/1/72'
  order='H I S S I H I H S' ;;
 noCache)
  export ZEROS3_WINDOW_CACHE_MIB=0 ZEROS3_CHUNK_CACHE_MIB=0
  export CASES='bulk/0/1/96 bulk/0/4/144 exe/5031/3/132'
  order='S H I H I S I S H' ;;
 loaded)
  export AUTH=1 SIDE='hist1 hist4' CASES='bulk/0/1/96 exe/0/1/56+scrub'
  order='I H H I' ;;
 unseen)
  lab=$(mktemp -d "${TMPDIR:?}/i.XXXXXX")
  mkdir "$lab/bin"
  ln -s "$(go env GOROOT)/pkg/tool/linux_amd64/asm" "$lab/bin/go"
  export GOROOT=$lab NOTRACE=1 SIDE='tiny' CASES='exe/0/3/192 exe/0/1/176'
  order='I H H I' ;;
 *) exit 2 ;;
esac
for arm in $order; do
 unset ZEROS3_PIPE_WORKERS
 case "$arm" in H) bin=$1;; I) bin=$2;; S) bin=$1; export ZEROS3_PIPE_WORKERS=1;; esac
 echo "arm=$arm HOLD=0 NOTRACE=${NOTRACE:-0} AUTH=${AUTH:-0} set=$3"
 "$bin" -test.run '^TestAstraLab$'
done
