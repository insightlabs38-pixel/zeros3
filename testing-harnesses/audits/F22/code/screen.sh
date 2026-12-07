#!/bin/bash
# F22 Phase A screening on the DF48 engine: uninstrumented counters + strace attribution.
# usage: screen.sh BIN OUTDIR [lanes...]   (lanes default: all)
set -euo pipefail
BIN=${1:?bin}; OUT=${2:?outdir}; shift 2
LANES=${*:-"tiny1 tiny16 dup16 mixed4 large1 churn"}
IOB=${IOB:-/home/user/bin/iobench}
W=${WORK:-/home/user/runs/screen}
mkdir -p "$OUT" "$W"
ST="strace -ff -ttt -y -s 0 -qq -e trace=%file,%desc,fsync,fdatasync,sync_file_range"
run() { # lane strace? args...
  local lane=$1 tr=$2; shift 2
  local extra=()
  if [ "$tr" = 1 ]; then
    rm -rf "$W/st-$lane"; mkdir -p "$W/st-$lane"
    extra=(-wrap "$ST -o $W/st-$lane/t")
  fi
  "$IOB" put -bin "$BIN" -store "$W/s-$lane-$tr" -out "$OUT/put.jsonl" -label "$lane$([ $tr = 1 ] && echo -strace)" \
     -manifest "$W/m-$lane-$tr.json" "${extra[@]}" "$@"
}
for lane in $LANES; do
  case $lane in
    tiny1)  run tiny1 0 -n 2000 -size 1024 -conc 1;  run tiny1 1 -n 300 -size 1024 -conc 1 ;;
    tiny16) run tiny16 0 -n 8000 -size 1024 -conc 16; run tiny16 1 -n 1600 -size 1024 -conc 16 ;;
    dup16)  run dup16 0 -n 4000 -size 1024 -conc 16 -content dup; run dup16 1 -n 800 -size 1024 -conc 16 -content dup ;;
    mixed4) run mixed4 0 -n 300 -sizes 4096,32768,262144,1048576,4194304 -content text -conc 4
            run mixed4 1 -n 100 -sizes 4096,32768,262144,1048576,4194304 -content text -conc 4 ;;
    large1) run large1 0 -n 4 -size 67108864 -conc 1; run large1 1 -n 2 -size 67108864 -conc 1 ;;
    churn)  run churn 0 -n 200 -size 65536 -versions 6 -delete 0.2 -conc 4
            run churn 1 -n 60 -size 65536 -versions 6 -delete 0.2 -conc 4 ;;
  esac
done
