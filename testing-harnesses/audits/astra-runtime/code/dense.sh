#!/bin/bash
# No span hits. Compare cache-off against default and larger program cache.
set -euo pipefail
unset AUTH HISTORY2 SIDE FOOTPRINT PRIME_LONG VERSIONS
export ZEROS3_G1_RETIRE_ALL=1 ZEROS3_WINDOW_CACHE_MIB=0 NOTRACE=1 HOLD=1 OBSERVE_XD=1
export CASES='exe/0/1/14'
[[ $("$1" -test.list '^TestAstraLab$') == TestAstraLab ]]
for n in 16 0 64 64 0 16;do
 echo "arm=cache$n HOLD=1 NOTRACE=1 AUTH=0 set=compiler"
 ZEROS3_XD_PROG_CACHE_MIB=$n "$1" -test.run '^TestAstraLab$'
done
