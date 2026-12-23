#!/bin/bash
# Initial size estimate, including uncached and production controls.
set -euo pipefail
unset ZEROS3_G1_RETIRE_ALL AUTH HISTORY2 SIDE HOLD NOTRACE FOOTPRINT PRIME_LONG ZEROS3_XD_PROG_CACHE_MIB VERSIONS
export OBSERVE_XD=1 OBSERVE_WIN=1
case "$3" in
 retired|uncached)
  export ZEROS3_G1_RETIRE_ALL=1 CASES='exe/3111/2/112 exe/5107/1/64 bulk/1537/3/96'
  order='K L L K'
  if [[ "$3" == uncached ]]; then
    export ZEROS3_XD_PROG_CACHE_MIB=0
    order='L K K L'
  fi ;;
 hold)
  lab=$(mktemp -d "${TMPDIR:?}/l.XXXXXX")
  mkdir "$lab/bin"
  ln -s "$(go env GOROOT)/pkg/tool/linux_amd64/cgo" "$lab/bin/go"
  export GOROOT=$lab ZEROS3_G1_RETIRE_ALL=1 NOTRACE=1
  export CASES='exe/197/2/160 exe/1987/3/144 exe/0/1/72'
  order='L K K L' ;;
 *) exit 2 ;;
esac
for arm in $order; do
 case "$arm" in K) bin=$1;; L) bin=$2;; esac
 echo "arm=$arm HOLD=0 NOTRACE=${NOTRACE:-0} AUTH=0 set=$3"
 "$bin" -test.run '^TestAstraLab$'
done
