#!/bin/bash
# Always start with a fresh window and drain planned history and tiny
# requests, even when the foreground runs longer than their schedule.
set -euo pipefail
unset STRIPES PREVIEW_KIB ZEROS3_CHUNK_CACHE_MIB PRIME_LONG HOLD NOTRACE ZEROS3_G1_RETIRE_ALL VERSIONS SAMPLE_RSS FOOTPRINT ZEROS3_PIPE_STREAMS ZEROS3_PIPE_WORKERS GOMAXPROCS PROFILE RUN_KIB OBSERVE_LONG
export PERIOD_US=40000 OBSERVE_WIN=1 ASTRA_MATCH=burst SIDE='long-hist4 tiny' AUTH=1
case "$2" in
 locale)
  # Debian libicu76:amd64 76.1-4 locale tables. This supplies input to
  # TestAstraLab's os.ReadFile only. Run the already-built test binary.
  src=/usr/lib/x86_64-linux-gnu/libicudata.so.76.1
  [[ $(sha256sum "$src"|cut -c1-64) == a04b2b906193fa1e40f968a3d16d7d6c844a1fafbdd5bce6e9f67b01c124ff24 ]]
  scratch=$(mktemp -d "${TMPDIR:?}/locale.XXXXXX")
  mkdir "$scratch/bin"
  ln -s "$src" "$scratch/bin/go"
  export GOROOT=$scratch GOMAXPROCS=2 ZEROS3_WINDOW_CACHE_MIB=24 CASES='exe/0/1/21';;
 pressure) export ZEROS3_WINDOW_CACHE_MIB=8 CASES='exe/0/1/19';;
 serial) export ZEROS3_WINDOW_CACHE_MIB=8 ZEROS3_PIPE_WORKERS=1 CASES=exe/0/1/19;;
 quota) export ZEROS3_WINDOW_CACHE_MIB=8 GOMAXPROCS=2 ZEROS3_PIPE_WORKERS=2 CASES=exe/0/1/19;;
 room) export ZEROS3_WINDOW_CACHE_MIB=16 CASES=exe/0/1/19;;
 compiler) export HOLD=1 GOMAXPROCS=2 ZEROS3_WINDOW_CACHE_MIB=24 CASES='exe/0/1/15';;
 held)
   scratch=$(mktemp -d "${TMPDIR:?}/replay.XXXXXX")
   mkdir "$scratch/bin"
   ln -s "$(go env GOROOT)/pkg/tool/linux_amd64/link" "$scratch/bin/go"
   export GOROOT=$scratch GOMAXPROCS=2 ZEROS3_WINDOW_CACHE_MIB=12 CASES='exe/0/1/29';;
 saturated) export ZEROS3_WINDOW_CACHE_MIB=32 CASES='exe/0/9/45';;
 *) exit 2;;
esac
echo "diagnostic=$2"
[[ $("$1" -test.list '^TestAstraLab$') == TestAstraLab ]]
python3 "$(dirname "$0")/noise.py" "$1" -test.run '^TestAstraLab$'
