#!/bin/bash
# buildq3.sh: held-out stores (A = pin binary, C = candidate binary + ZEROS3_F34_ZIP_INDEX=1) and d-wheel build A/A repeat.
log=/home/user/f34/stage/raw/builds/queue.b3.log
run() { b=$1; e=$2; shift 2; echo "$(date -u +%T) $b $e $*" >> $log; env $e BIN=/home/user/f34/bin/f34lab.$b.test /home/user/f34/stage/code/build1.sh "$1" "$2" ogsk "$3" > /dev/null; }
for f in h-rand h-sqlite h-tgz h-sdist h-pywheel h-gotgz h-wheel; do
  run pin F34_NOP=1 $f strong b1
  run c3 ZEROS3_F34_ZIP_INDEX=1 $f strong c
done
run pin F34_NOP=1 h-parquet default b1
run c3 ZEROS3_F34_ZIP_INDEX=1 h-parquet default c
# build-side A/A for H1's optimize CPU bar (post-freeze repeat, same binaries and switches as the dev stores)
run pin F34_NOP=1 d-wheel strong b1r2
run c3 ZEROS3_F34_ZIP_INDEX=1 d-wheel strong zi1r2
run c3 F34_NOP=1 d-wheel strong a1
echo "$(date -u +%T) done" >> $log
