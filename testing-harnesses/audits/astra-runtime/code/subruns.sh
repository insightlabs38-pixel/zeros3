#!/bin/bash
# Compare two CD-based builds using the same HTTP lab. The staggered GET
# starts come from packed.go.txt. Raw, solo and striped controls. No
# window cache, so each process observes demand during actual reads.
set -euo pipefail
unset STRIPES PREVIEW_KIB ZEROS3_CHUNK_CACHE_MIB AUTH PRIME_LONG HOLD NOTRACE ZEROS3_G1_RETIRE_ALL VERSIONS SIDE SAMPLE_RSS FOOTPRINT ZEROS3_WINDOW_CACHE_MIB ZEROS3_PIPE_STREAMS ZEROS3_PIPE_WORKERS GOMAXPROCS PROFILE RUN_KIB OBSERVE_WIN OBSERVE_LONG
export PERIOD_US=40000 ZEROS3_WINDOW_CACHE_MIB=0
fixture() {
 local scratch
 scratch=$(mktemp -d "${TMPDIR:?}/align.XXXXXX")
 mkdir "$scratch/bin"
 ln -s "$(go env GOROOT)/pkg/tool/linux_amd64/$1" "$scratch/bin/go"
 export GOROOT=$scratch
}
order='CD CF CF CD'
case "$3" in
 range) fixture vet
  export AUTH=1 SIDE='long-hist4 tiny' GOMAXPROCS=2 CASES='exe/4673/3/118 exe/4673/3/118 bulk/4673/3/118 exe/4673/3/118';;
 ordinary) export CASES='exe/4791/1/40 exe/4791/5/114 exe/7043/6/101 exe/0/4/55'
  order='CF CD CD CF';;
 held) fixture link
  export CASES='exe/4429/4/109 exe/5173/6/91+scrub' SIDE='tiny medium' PERIOD_US=8000;;
 disjoint) export HOLD=1 STRIPES=1 ZEROS3_CHUNK_CACHE_MIB=0 ZEROS3_PIPE_WORKERS=1 CASES='exe/4251/5/127 exe/5501/4/123'
  order='CF CD CD CF';;
 sampled) fixture vet
  export GOMAXPROCS=2 NOTRACE=1 FOOTPRINT=1 SAMPLE_RSS=1 CASES='exe/4673/3/118';;
 profile) fixture vet
  export GOMAXPROCS=2 NOTRACE=1 CASES='exe/4673/3/305'
  order='CD CF';;
 *) exit 2;;
esac
i=0
for arm in $order;do
 i=$((i+1))
 if ((i<=${SKIP_DONE:-0}));then continue;fi
 bin=$1
 if [[ $arm == CF ]];then bin=$2;fi
 if [[ $3 == profile ]];then export PROFILE=$(mktemp "${TMPDIR:?}/alignprof.XXXXXX");fi
 echo "arm=$arm HOLD=${HOLD:-0} NOTRACE=${NOTRACE:-0} AUTH=${AUTH:-0} set=$3"
 [[ $("$bin" -test.list '^TestAstraLab$') == TestAstraLab ]]
 python3 "$(dirname "$0")/noise.py" "$bin" -test.run '^TestAstraLab$'
 if [[ $3 == profile ]];then
  env -u GOROOT go tool pprof -top -cum -nodefraction=0 -nodecount=32 -show='zeros3\.|compress/flate|memequal' "$bin" "$PROFILE"
 fi
done
