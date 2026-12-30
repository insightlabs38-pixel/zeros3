#!/bin/bash
# Start each three-range sequence with empty window, program and
# chunk caches. Preserve within-sequence history including edge keys.
set -euo pipefail
unset HISTORY2 AUTH PRIME_LONG HOLD NOTRACE VERSIONS SIDE SAMPLE_RSS FOOTPRINT ZEROS3_XD_PROG_CACHE_MIB PROFILE
export ZEROS3_G1_RETIRE_ALL=1 OBSERVE_WIN=1 OBSERVE_XD=1 PERIOD_US=8000 GOMAXPROCS=2 ZEROS3_WINDOW_CACHE_MIB=16
case "$2" in
 locale)
  # Debian libicu76:amd64 76.1-4 locale tables. This supplies input to
  # TestAstraLab's os.ReadFile only. Run the already-built test binary.
  src=/usr/lib/x86_64-linux-gnu/libicudata.so.76.1
  [[ $(sha256sum "$src"|cut -c1-64) == a04b2b906193fa1e40f968a3d16d7d6c844a1fafbdd5bce6e9f67b01c124ff24 ]]
  scratch=$(mktemp -d "${TMPDIR:?}/locale.XXXXXX")
  mkdir "$scratch/bin"
  ln -s "$src" "$scratch/bin/go"
  export GOROOT=$scratch CASES='exe/1747/2/53 exe/3659/1/41 exe/5231/4/45';;
 fresh) unset GOMAXPROCS; export HOLD=1 SIDE="tiny medium" CASES="exe/1111/1/93 exe/3167/1/93 exe/5093/4/128";;
 compiler) export HOLD=1 CASES='exe/1111/1/43 exe/3167/1/33 exe/5093/4/41';;
 held|alone)
  scratch=$(mktemp -d "${TMPDIR:?}/vintage.XXXXXX")
  mkdir "$scratch/bin"
  ln -s "$(go env GOROOT)/pkg/tool/linux_amd64/vet" "$scratch/bin/go"
  export GOROOT=$scratch CASES='exe/1223/2/139 exe/3913/2/95 exe/56/3/599'
  if [[ "$2" == held ]];then export SIDE='tiny medium';fi;;
 *) exit 2;;
esac
echo "diagnostic=$2"
[[ $("$1" -test.list '^TestAstraLab$') == TestAstraLab ]]
python3 "$(dirname "$0")/noise.py" "$1" -test.run '^TestAstraLab$'
