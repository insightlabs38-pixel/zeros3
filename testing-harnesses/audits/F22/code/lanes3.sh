#!/bin/bash
# F22 maintenance lanes (history prune -> gc -> repack -> compact), one pin. usage: lanes3.sh BIN OUTDIR [tag]
set -u
BIN=$1; OUT=$2; TAG=${3:-df48}; W=/home/user/runs/lanes3-$TAG; IOB=/home/user/bin/iobench
mkdir -p "$OUT"; rm -rf "$W"; mkdir -p "$W"
R=$OUT/lanes3-$TAG.jsonl
ST="strace -ff -ttt -y -s 0 -qq -e trace=%file,%desc,fsync,fdatasync,sync_file_range"
M=$W/s-maint
$IOB put -bin $BIN -store $M -n 300 -size 65536 -content text -versions 6 -edit 0.05 -delete 0.25 -conc 4 -label mt-load-$TAG -out $R -manifest $W/m-maint.json
cp -a $M $W/s-pristine
run() { # label, strace?, args...
  local l=$1 s=$2; shift 2
  if [ "$s" = 1 ]; then mkdir -p $W/st-$l; $IOB exec -store $M -label $l-$TAG -out $R -wrap "$ST -o $W/st-$l/t" -- $BIN "$@"
  else $IOB exec -store $M -label $l-$TAG -out $R -- $BIN "$@"; fi
}
for pass in plain strace; do
  rm -rf $M; cp -a $W/s-pristine $M
  s=0; [ $pass = strace ] && s=1
  run mt-prune-$pass $s versions prune -store $M -bucket b -keep-last 1 -apply -json
  run mt-gc-$pass $s gc -store $M -apply -json
  run mt-repack-$pass $s repack -store $M -apply -json
  run mt-compact-$pass $s compact -store $M -json
  $IOB get -bin $BIN -store $M -manifest $W/m-maint.json -conc 4 -mode whole -label mt-verify-$pass-$TAG -out $R
done
echo LANES3-DONE
