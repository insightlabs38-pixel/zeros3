#!/bin/bash
# F15 (DF25/F9 cold method, for comparison only): copy a lane store, move every pack to cold and recode (LZRC), report allocation without plan-cache
set -e
src=$1; dst=$2; Z=${Z:?set Z to the engine binary}
rm -rf $dst; cp -a $src $dst; rm -f $dst/LOCK $dst/.b6-*; rm -rf $dst/plan-cache
$Z tier init -store $dst -tier cold >/dev/null
$Z tier move -store $dst -from hot -to cold -all -apply >/dev/null
$Z repack -store $dst -tier cold -recompress -record-blocks 64 -max-live-percent 100 -apply >/dev/null
$Z verify -store $dst >/dev/null 2>&1 && v=ok || v=FAIL
a=$(find $dst -type f -printf '%b\n' | awk '{s+=$1*512} END{print s}')
b=$(find $dst/bodies -type f -printf '%b\n' 2>/dev/null | awk '{s+=$1*512} END{print s+0}')
echo "$src cold_alloc=$a bodies=$b verify=$v"
