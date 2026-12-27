#!/bin/bash
# Warm triplet plus six balanced permutations, matched arrivals.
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
export SIDE='tiny medium' NOTRACE=1 GOMAXPROCS=2
case "$2" in
 mixed|range|held)
  if [[ $2 == held ]];then
     source_set fc1a496d06673a74e30e416080564265a8f535bd 20891c8615d0d34648d9c68066ae5d8be3630748 a3df65cdce4315d18bbc6b88f3b425b3b87b1993 dc779d26625f2025022e3549c79790f19dcf935c eaada4963774dcefad7ea9a393ce43a131dc83b6
  else
     source_set e00d657e8dedbd404197c7208f7387682378889b e8287d5713e25b58345e0d5306e30a1994bc1ce7 e89bcfb48c1a97ef43c3c23373cd5dd4ad7fbb90 06e2b9dda38e750dec5eec97804ce12a9b8eb350 f668c49236441474132e17cf0bc7d65d3a42db9d
  fi
  spec=rev4/0/5/211
  if [[ $2 == range ]];then spec=rev3/2713/4/597;fi;;
 retired) export ZEROS3_G1_RETIRE_ALL=1;spec=exe/2023/2/139;;
 *) exit 2;;
esac
CASES=
for v in BJ BR AXG  BJ AXG BR  AXG BR BJ  BR BJ AXG  AXG BJ BR  BR AXG BJ  BJ BR AXG;do
 CASES+=" $v:$spec"
done
export CASES
echo "set=$2"
[[ $("$1" -test.list '^TestAstraLab$') == TestAstraLab ]]
python3 "$(dirname "$0")/noise.py" "$1" -test.run '^TestAstraLab$'
