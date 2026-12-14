#!/bin/bash
# buildq4.sh: rest of buildq3 after the environment restart (h-gotgz c rebuilt), then d-wheel build A/A alone, then held-out reads.
log=/home/user/f34/stage/raw/builds/queue.b3.log
run() { b=$1; e=$2; shift 2; echo "$(date -u +%T) $b $e $*" >> $log; env $e BIN=/home/user/f34/bin/f34lab.$b.test /home/user/f34/stage/code/build1.sh "$1" "$2" ogsk "$3" > /dev/null; }
run c3 ZEROS3_F34_ZIP_INDEX=1 h-gotgz strong c
run pin F34_NOP=1 h-wheel strong b1
run c3 ZEROS3_F34_ZIP_INDEX=1 h-wheel strong c
run pin F34_NOP=1 h-parquet default b1
run c3 ZEROS3_F34_ZIP_INDEX=1 h-parquet default c
run pin F34_NOP=1 h-sqlite strong b1
run c3 ZEROS3_F34_ZIP_INDEX=1 h-sqlite strong c
until [ -e /home/user/f34/stage/raw/tests/race.done ]; do sleep 10; done
run pin F34_NOP=1 d-wheel strong b1r2
run c3 ZEROS3_F34_ZIP_INDEX=1 d-wheel strong zi1r2
run c3 F34_NOP=1 d-wheel strong a1
echo "$(date -u +%T) done" >> $log
/home/user/f34/stage/code/runplan.sh /home/user/f34/stage/plans/ph
