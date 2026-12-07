#!/bin/bash
# F22 read and maintenance lanes on one pin. usage: lanes2.sh BIN OUTDIR
set -u
BIN=$1; OUT=$2; W=/home/user/runs/lanes2; IOB=/home/user/bin/iobench
mkdir -p "$OUT"; rm -rf "$W"; mkdir -p "$W"
R=$OUT/lanes2.jsonl
ST="strace -ff -ttt -y -s 0 -qq -e trace=%file,%desc,fsync,fdatasync,sync_file_range"
# ---- read store: 2000 x 1 KiB rand + 60 mixed text objects
S=$W/s-read
$IOB put -bin $BIN -store $S -n 2000 -size 1024 -content rand -conc 16 -label rd-load-tiny -out $R -manifest $W/m-tiny.json
$IOB put -bin $BIN -store $S -keep -keyprefix m -n 60 -sizes 4096,65536,1048576,4194304,16777216 -content text -conc 4 -seed 11 -label rd-load-mixed -out $R -manifest $W/m-mixed.json
# tiny: process-cold/OS-warm, then OS-cold, then a 2-pass (second pass process-warm)
$IOB get -bin $BIN -store $S -manifest $W/m-tiny.json -conc 1 -mode whole -label get-tiny-c1-oswarm -out $R
$IOB get -bin $BIN -store $S -manifest $W/m-tiny.json -conc 1 -mode whole -cold -label get-tiny-c1-oscold -out $R
$IOB get -bin $BIN -store $S -manifest $W/m-tiny.json -conc 16 -mode whole -reps 2 -label get-tiny-c16-2pass -out $R
mkdir -p $W/st-get; $IOB get -bin $BIN -store $S -manifest $W/m-tiny.json -conc 1 -mode whole -label get-tiny-c1-strace -out $R -wrap "$ST -o $W/st-get/t"
# mixed: whole and ranges, warm and cold
for m in whole r4k r64k r1m; do
  $IOB get -bin $BIN -store $S -manifest $W/m-mixed.json -conc 4 -mode $m -reps 2 -label get-mixed-$m-warm -out $R
  $IOB get -bin $BIN -store $S -manifest $W/m-mixed.json -conc 4 -mode $m -cold -label get-mixed-$m-cold -out $R
done
mkdir -p $W/st-getr; $IOB get -bin $BIN -store $S -manifest $W/m-mixed.json -conc 1 -mode r64k -label get-mixed-r64k-strace -out $R -wrap "$ST -o $W/st-getr/t"
# ---- maintenance store: churned text objects with deletes
M=$W/s-maint
$IOB put -bin $BIN -store $M -n 300 -size 65536 -content text -versions 6 -edit 0.05 -delete 0.25 -conc 4 -label mt-load -out $R -manifest $W/m-maint.json
cp -a $M $W/s-maint-pristine
$IOB exec -store $M -label mt-gc-dry -out $R -- $BIN gc -store $M -json
$IOB exec -store $M -label mt-gc-apply -out $R -- $BIN gc -store $M -apply -json
$IOB exec -store $M -label mt-repack-apply -out $R -- $BIN repack -store $M -apply -json
$IOB exec -store $M -label mt-compact -out $R -- $BIN compact -store $M -json
$IOB get -bin $BIN -store $M -manifest $W/m-maint.json -conc 4 -mode whole -label mt-verify-after -out $R
# strace attribution of repack on a pristine copy
rm -rf $M; cp -a $W/s-maint-pristine $M
$IOB exec -store $M -label mt-gc-apply-2 -out $R -- $BIN gc -store $M -apply -json
mkdir -p $W/st-repack; $IOB exec -store $M -label mt-repack-strace -out $R -wrap "$ST -o $W/st-repack/t" -- $BIN repack -store $M -apply -json
$IOB get -bin $BIN -store $M -manifest $W/m-maint.json -conc 4 -mode whole -label mt-verify-after-2 -out $R
echo LANES2-DONE
