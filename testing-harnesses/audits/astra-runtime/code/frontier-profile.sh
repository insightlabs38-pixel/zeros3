#!/bin/bash
# Keep the held-out executable, two Ps and seven whole readers. No
# dynamic side load or trace. A and CF are the same binary. Fresh
# signed clients for each arm, with aggregate CPU sampled on both ends.
set -euo pipefail
unset BURSTS STRIPES PREVIEW_KIB ZEROS3_CHUNK_CACHE_MIB PRIME_LONG HOLD ZEROS3_G1_RETIRE_ALL VERSIONS SIDE SAMPLE_RSS FOOTPRINT ZEROS3_PIPE_STREAMS ZEROS3_PIPE_WORKERS PROFILE RUN_KIB OBSERVE_WIN OBSERVE_LONG
export PERIOD_US=40000 NOTRACE=1 AUTH=1 ZEROS3_WINDOW_CACHE_MIB=0 GOMAXPROCS=2 CASES=exe/0/7/113
d=$(mktemp -d "${TMPDIR:?}/frontierprof.XXXXXX")
mkdir "$d/bin"
ln -s "$(go env GOROOT)/pkg/tool/linux_amd64/vet" "$d/bin/go"
i=0
for a in CF DA A A DA CF;do
 i=$((i+1))
 if ((i<=${SKIP_DONE:-0}));then continue;fi
 b=$1
 if [[ $a == DA ]];then b=$2;fi
 [[ $("$b" -test.list '^TestAstraLab$') == TestAstraLab ]]
 echo "arm=$a HOLD=0 NOTRACE=1 AUTH=1 set=isolated"
 PROFILE="$d/cpu$i" GOROOT="$d" python3 "$(dirname "$0")/noise.py" "$b" -test.run '^TestAstraLab$'
 go tool pprof -top -nodecount=14 "$b" "$d/cpu$i"
 go tool pprof -top -cum -nodefraction=0 -nodecount=36 -show='zeros3\.|compress/flate' "$b" "$d/cpu$i"
 echo "profiled=$i"
done
