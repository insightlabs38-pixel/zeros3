#!/bin/bash
# A separate diagnostic on the existing binaries. Trace only the server
# process, including in-process load clients. Keep child timing separate.
set -euo pipefail
unset ASTRA_SUBPROCESS ZEROS3_G1_RETIRE_ALL ZEROS3_WINDOW_CACHE_MIB ZEROS3_PIPE_WORKERS
export GOMAXPROCS=2 PULSE_WORK=mix PULSE_CLIENTS=4
[[ ! -e "$3" && ! -e "$3.zst" ]]
[[ $(git hash-object "$(dirname "$0")/pulse.go.txt") == 7445288b88539700428f0a8216b3048f76aff86d ]]
[[ $("$1" -test.list '^TestAstraPulse(Side)?$') == $'TestAstraPulseSide\nTestAstraPulse' ]]
case $2 in AP0|AXH|BU) ;; *) exit 2;; esac
echo "arm=$2 procs=2 work=mix clients=4 trace=on"
timeout 70 python3 "$(dirname "$0")/usage.py" "$1" -test.run '^TestAstraPulse$' -test.trace "$3" -test.timeout 50s
sha256sum "$3"|cut -d' ' -f1
