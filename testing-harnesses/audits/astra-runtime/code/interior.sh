#!/bin/bash
# Repeated unaligned long ranges. Compare with no reuse, other clients,
# constrained cache and an unseen binary. Each arm starts a fresh store.
set -euo pipefail
unset ZEROS3_G1_RETIRE_ALL AUTH HISTORY2 SIDE HOLD NOTRACE FOOTPRINT PRIME_LONG ZEROS3_XD_PROG_CACHE_MIB VERSIONS ZEROS3_WINDOW_CACHE_MIB
export OBSERVE_XD=1 OBSERVE_WIN=1
case "$3" in
 retired|tight|mixed)
  export ZEROS3_G1_RETIRE_ALL=1 CASES='exe/3111/2/112 exe/5107/1/64 bulk/1537/3/96'
  order='L M M L'
  if [[ $3 == tight ]]; then
    export ZEROS3_WINDOW_CACHE_MIB=8
    order='M L L M'
  elif [[ $3 == mixed ]]; then
    export SIDE='tiny medium' CASES='exe/3027/2/128'
  fi ;;
 ordinary)
  export CASES='exe/2707/3/132 bulk/1537/1/120 exe/0/1/72'
  order='M L L M' ;;
 hold)
  lab=$(mktemp -d "${TMPDIR:?}/interior.XXXXXX")
  mkdir "$lab/bin"
  ln -s "$(go env GOROOT)/bin/gofmt" "$lab/bin/go"
  export GOROOT=$lab ZEROS3_G1_RETIRE_ALL=1 NOTRACE=1
  export CASES='exe/2191/1/120 exe/1701/3/180 exe/0/1/54'
  order='M L L M' ;;
 *) exit 2 ;;
esac
for arm in $order; do
 case "$arm" in L) bin=$1;; M) bin=$2;; esac
 echo "arm=$arm HOLD=0 NOTRACE=${NOTRACE:-0} AUTH=0 set=$3"
 "$bin" -test.run '^TestAstraLab$'
done
