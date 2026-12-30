#!/bin/bash
# Signed native GETs against actual CF and DP. A repeats CF. Both
# executables with their ordinary per-reader policy, no fixture eviction.
set -euo pipefail
unset BURSTS STRIPES PREVIEW_KIB AUTH PRIME_LONG HOLD NOTRACE ZEROS3_G1_RETIRE_ALL VERSIONS SIDE SAMPLE_RSS FOOTPRINT ZEROS3_PIPE_STREAMS ZEROS3_PIPE_WORKERS GOMAXPROCS PROFILE RUN_KIB OBSERVE_WIN OBSERVE_LONG ZEROS3_PIPE_INFLIGHT_MIB ZEROS3_PIPE_MIN_MIB ZEROS3_PIPE_RUN_KIB
export PERIOD_US=40000 ZEROS3_WINDOW_CACHE_MIB=0 ZEROS3_CHUNK_CACHE_MIB=0
case "$3" in
 local) export CASES="bulk/0/1/77 bulk/0/4/118 exe/0/2/31";order="CF DP A A DP CF";;
 stripe) export STRIPES=1 CASES="bulk/2417/3/123 exe/4251/3/79";order="DP A CF CF A DP";;
 held)
    dir=$(mktemp -d "${TMPDIR:?}/steady.XXXXXX")
    mkdir "$dir/bin"
    ln -s "$(go env GOROOT)/pkg/tool/linux_amd64/vet" "$dir/bin/go"
    export GOROOT=$dir CASES="exe/0/5/71 bulk/0/4/109"
    order="A CF DP DP CF A";;
 *) exit 2;;
esac
i=0
for arm in $order;do
 i=$((i+1))
 if ((i<=${SKIP_DONE:-0}));then continue;fi
 bin=$1
 if [[ $arm == DP ]];then bin=$2;fi
 [[ $("$bin" -test.list '^TestAstraLab$') == TestAstraLab ]]
 echo "arm=$arm HOLD=0 NOTRACE=0 AUTH=0 set=$3"
 python3 "$(dirname "$0")/noise.py" "$bin" -test.run '^TestAstraLab$'
done
