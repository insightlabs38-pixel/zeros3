#!/bin/bash
set -euo pipefail
unset HISTORY2 AUTH PRIME_LONG HOLD ZEROS3_G1_RETIRE_ALL SIDE SAMPLE_RSS FOOTPRINT PROFILE NOTRACE VERSIONS
export PERIOD_US=5000 ZEROS3_WINDOW_CACHE_MIB=0 APART=1 GOMAXPROCS=2 ZEROS3_PIPE_WORKERS=2
[[ $("$1" -test.list '^TestAstraDemand$') == TestAstraDemand ]]
case $2 in
 serial) export ZEROS3_PIPE_STREAMS=0;;
 workers) export ZEROS3_PIPE_STREAMS=3;;
 *) exit 2;;
esac
python3 "$(dirname "$0")/usage.py" "$1" -test.run '^TestAstraDemand$'
