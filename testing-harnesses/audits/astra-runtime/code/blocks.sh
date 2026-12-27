#!/bin/bash
# Warm once per mode, then every permutation of the three policies.
# Fresh processes in rolling.sh isolate retained pools and post-GC RSS.
set -euo pipefail
unset STRIPES PREVIEW_KIB ZEROS3_CHUNK_CACHE_MIB AUTH PRIME_LONG HOLD NOTRACE ZEROS3_G1_RETIRE_ALL VERSIONS SIDE SAMPLE_RSS FOOTPRINT ZEROS3_WINDOW_CACHE_MIB ZEROS3_PIPE_STREAMS ZEROS3_PIPE_WORKERS GOMAXPROCS
export PERIOD_US=40000 ZEROS3_WINDOW_CACHE_MIB=0 OUTPUT_POLICY=base
case "$2" in
 held|whole)
   scratch=$(mktemp -d "${TMPDIR:?}/held.XXXXXX")
   mkdir "$scratch/bin"
   ln -s "$(go env GOROOT)/pkg/tool/linux_amd64/vet" "$scratch/bin/go"
   export GOROOT=$scratch AUTH=1 SIDE='long-hist4 tiny' GOMAXPROCS=2 ZEROS3_PIPE_STREAMS=12 ZEROS3_PIPE_WORKERS=2
   spec=exe/4673/3/132
   if [[ $2 == whole ]];then spec=exe/0/9/87;fi;;
 mixed) export AUTH=1 SIDE='long-hist4 tiny' ZEROS3_PIPE_STREAMS=16 ZEROS3_PIPE_WORKERS=3;spec=exe/0/10/61;;
 typical) export SIDE='tiny medium' PERIOD_US=8000;spec=exe/0/4/62;;
 *) exit 2;;
esac
CASES=
for v in base wave roll  base roll wave  roll wave base  wave base roll  roll base wave  wave roll base  base wave roll;do
 CASES+=" $v:$spec"
done
export CASES
echo "set=$2"
[[ $("$1" -test.list '^TestAstraLab$') == TestAstraLab ]]
python3 "$(dirname "$0")/noise.py" "$1" -test.run '^TestAstraLab$'
