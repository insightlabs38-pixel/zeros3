#!/bin/bash
# Compare frame selection in a contiguous long range. Store opened afresh per arm.
set -euo pipefail
unset AUTH HOLD FOOTPRINT VERSIONS HISTORY2 PRIME_LONG SIDE ZEROS3_XD_PROG_CACHE_MIB
export NOTRACE=1 OBSERVE_XD=1 ZEROS3_WINDOW_CACHE_MIB=0 ZEROS3_G1_RETIRE_ALL=1
case "$3" in
 compiler) export HOLD=1 CASES='exe/6145/2/40 exe/0/1/16'; order='Q V V Q';;
 space) export HOLD=1 FOOTPRINT=1 CASES='exe/0/1/10'; order='V Q Q V';;
 typical) export CASES='exe/3111/2/100 bulk/1537/3/120 exe/0/1/48'; order='V Q Q V';;
 shifted)
  store=$(mktemp -d "${TMPDIR:?}/shift.XXXXXX")
  mkdir "$store/bin"
  ln -s "$(go env GOROOT)/pkg/tool/linux_amd64/fix" "$store/bin/go"
  export GOROOT=$store CASES='exe/2033/3/132 exe/0/1/60'
  order='Q V V Q';;
 *) exit 2;;
esac
for arm in $order;do
 case "$arm" in Q) bin=$1;; V) bin=$2;; esac
 echo "arm=$arm HOLD=${HOLD:-0} NOTRACE=1 AUTH=0 set=$3"
 [[ $("$bin" -test.list '^TestAstraLab$') == TestAstraLab ]]
 "$bin" -test.run '^TestAstraLab$'
done
