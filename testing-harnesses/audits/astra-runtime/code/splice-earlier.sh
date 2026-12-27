#!/bin/bash
# Short BRI diagnostic only, same disjoint historical input as splice.sh held.
set -euo pipefail
unset AUTH HISTORY2 HOLD PRIME_LONG NOTRACE ZEROS3_G1_RETIRE_ALL SIDE SAMPLE_RSS FOOTPRINT PROFILE VERSIONS ZEROS3_WINDOW_CACHE_MIB ZEROS3_XD_PROG_CACHE_MIB ZEROS3_CHUNK_CACHE_MIB GOMAXPROCS
export PERIOD_US=8000 OBSERVE_XD=1 ZEROS3_WINDOW_CACHE_MIB=0
source_set() {
 export VERSIONS=$(mktemp -d "${TMPDIR:?}/splice.XXXXXX")
 local i=0 ref
 for ref in "$@";do
  git merge-base --is-ancestor "$ref" f668c49236441474132e17cf0bc7d65d3a42db9d
  git show "$ref:zeros3.go" > "$VERSIONS/$i"
  i=$((i+1))
 done
}
export NOTRACE=1
  source_set fc1a496d06673a74e30e416080564265a8f535bd 20891c8615d0d34648d9c68066ae5d8be3630748 a3df65cdce4315d18bbc6b88f3b425b3b87b1993 dc779d26625f2025022e3549c79790f19dcf935c eaada4963774dcefad7ea9a393ce43a131dc83b6
export CASES='rev2/1837/1/87 rev3/2491/3/99 rev4/0/5/72'
echo "arm=BRI set=earlier NOTRACE=1 AUTH=0 HOLD=0"
[[ $("$1" -test.list '^TestAstraLab$') == TestAstraLab ]]
"$1" -test.run '^TestAstraLab$'
