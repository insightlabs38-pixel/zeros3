#!/bin/bash
# G vs H. Third argument names the comparison. Hold out the Go fix tool.
set -euo pipefail
unset ZEROS3_PIPE_WORKERS ZEROS3_CHUNK_CACHE_MIB ZEROS3_WINDOW_CACHE_MIB HOLD AUTH NOTRACE
case "$3" in
 forced)
  export ZEROS3_PIPE_WORKERS=1 ZEROS3_CHUNK_CACHE_MIB=0 ZEROS3_WINDOW_CACHE_MIB=0
  export CASES='bulk/0/1/1 bulk/0/1/96 exe/0/1/60 medium/0/4/160 exe/2048/3/128'
  order='G H H G' ;;
 native)
  export CASES='medium/0/1/192 exe/2048/3/144 bulk/0/4/120 exe/8192/3/96 exe/0/1/64'
  order='H G G H G H' ;;
 hold)
  lab=$(mktemp -d "${TMPDIR:?}/h.XXXXXX")
  mkdir "$lab/bin"
  ln -s "$(go env GOROOT)/pkg/tool/linux_amd64/fix" "$lab/bin/go"
  export GOROOT=$lab NOTRACE=1
  export CASES='exe/0/1/1 exe/3077/1/120 exe/3077/4/160 exe/0/3/120+scrub'
  order='G H H G' ;;
 *) exit 2 ;;
esac
for arm in $order; do
 case "$arm" in G) bin=$1;; H) bin=$2;; esac
 echo "arm=$arm HOLD=0 NOTRACE=${NOTRACE:-0} AUTH=0 set=$3"
 "$bin" -test.run '^TestAstraLab$'
done
