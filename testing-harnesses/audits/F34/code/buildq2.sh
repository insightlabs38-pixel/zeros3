#!/bin/bash
# buildq2.sh TAG: F34 dev build queue 2 (serial). Each line: BIN-name ENV FAM POLICY TAG
log=/home/user/f34/stage/raw/builds/queue.$1.log
run() { b=$1; e=$2; shift 2; echo "$(date -u +%T) $b $e $*" >> $log; env $e BIN=/home/user/f34/bin/f34lab.$b.test /home/user/f34/stage/code/build1.sh "$1" "$2" ogsk "$3" > /dev/null; }
run pin F34_NOP=1 d-pywheel default b1
run pin F34_NOP=1 d-pywheel strong b1
run c2 ZEROS3_F34_ZIP_INDEX=1 d-wheel strong zi1
run c2 ZEROS3_F34_ZIP_INDEX=1 d-pywheel strong zi1
run c2 ZEROS3_ARCHIVE_EXPLICIT_HEADERS=1 d-tgz strong xh
run c2 ZEROS3_ARCHIVE_EXPLICIT_HEADERS=1 d-sdist strong xh
for u in 4 8 32; do
  run c2 ZEROS3_F34_UNIT_TARGET=$u d-tgz strong u$u
  run c2 ZEROS3_F34_UNIT_TARGET=$u d-sdist strong u$u
done
echo "$(date -u +%T) done" >> $log
