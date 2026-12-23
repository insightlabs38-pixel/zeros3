#!/bin/bash
# Plan under a byte ceiling. Use production geometry and smaller windows.
set -euo pipefail
unset SIDE HOLD AUTH NOTRACE HISTORY2 FOOTPRINT PRIME_LONG OBSERVE_XD OBSERVE_WIN ZEROS3_G1_RETIRE_ALL ZEROS3_PIPE_INFLIGHT_MIB ZEROS3_PIPE_RUN_KIB ZEROS3_PIPE_WORKERS
case "$3" in
 default)
  export CASES='exe/0/1/72 bulk/0/4/128 exe/5391/3/108'
  order='M N N M' ;;
 constrained)
  export ZEROS3_PIPE_INFLIGHT_MIB=1 ZEROS3_PIPE_RUN_KIB=384
  export CASES='exe/0/1/72 bulk/5131/1/132'
  order='N M M N' ;;
 side)
  export SIDE='tiny medium' CASES='exe/0/1/68 bulk/0/1/84'
  order='M N N M' ;;
 held)
  lab=$(mktemp -d "${TMPDIR:?}/budget.XXXXXX")
  mkdir "$lab/bin"
  ln -s "$(go env GOROOT)/pkg/tool/linux_amd64/compile" "$lab/bin/go"
  export GOROOT=$lab NOTRACE=1 ZEROS3_PIPE_INFLIGHT_MIB=2
  export CASES='exe/14111/2/64 exe/0/1/42'
  order='N M M N' ;;
 *) exit 2 ;;
esac
for arm in $order; do
 case "$arm" in M) bin=$1;; N) bin=$2;; esac
 echo "arm=$arm HOLD=0 NOTRACE=${NOTRACE:-0} AUTH=0 set=$3"
 "$bin" -test.run '^TestAstraLab$'
done
