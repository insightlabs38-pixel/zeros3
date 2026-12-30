#!/bin/bash
# Per-fixture eviction request before each pair of otherwise identical
# bursts. Zero window and chunk cache. Keep the extracted origin in RAM
# for the byte oracle. Request-level setup, metadata and pools can be warm.
set -euo pipefail
unset STRIPES PREVIEW_KIB AUTH PRIME_LONG HOLD NOTRACE ZEROS3_G1_RETIRE_ALL VERSIONS SIDE FOOTPRINT ZEROS3_PIPE_STREAMS ZEROS3_PIPE_WORKERS GOMAXPROCS PROFILE RUN_KIB OBSERVE_WIN OBSERVE_LONG ZEROS3_PIPE_INFLIGHT_MIB ZEROS3_PIPE_MIN_MIB ZEROS3_PIPE_RUN_KIB
export PERIOD_US=40000 ZEROS3_WINDOW_CACHE_MIB=0 ZEROS3_CHUNK_CACHE_MIB=0 SAMPLE_RSS=1
case "$2" in
 native) export POLICY=0 CASES="bulk/0/1/1 bulk/0/4/4 exe/0/2/2";;
 prefix) export POLICY=2 PREVIEW_KIB=309 CASES="exe/0/6/6 exe/309/6/6";;
 held)
    dir=$(mktemp -d "${TMPDIR:?}/coldheld.XXXXXX")
    mkdir "$dir/bin"
    ln -s "$(go env GOROOT)/pkg/tool/linux_amd64/vet" "$dir/bin/go"
    export GOROOT=$dir POLICY=2 CASES="exe/0/5/5 bulk/0/4/4";;
 *) exit 2;;
esac
echo "diagnostic=$2"
[[ $("$1" -test.list '^TestAstraLab$') == TestAstraLab ]]
python3 "$(dirname "$0")/noise.py" "$1" -test.run '^TestAstraLab$'
