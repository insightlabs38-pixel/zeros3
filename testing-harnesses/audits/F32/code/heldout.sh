#!/bin/bash
# heldout.sh: the frozen held-out arms (code/FROZEN.md), serial, after the dev matrix.
L=/home/user/f32/stage/raw/runs/heldout.log
R=/home/user/f32/stage/code/run1.sh
M1=/home/user/f32/bin/f32lab.m1.test
log() { echo "$(date -u +%T) $*" >> $L; }
for f in c-tgz c-sdist c-gotgz c-goelf c-wheel c-model c-parquet c-sqlite ctl-rand; do
  unset F32_NREADS; [ $f = c-wheel ] && export F32_NREADS=32 # amendment 1 (FROZEN.md)
  log "$f A0"; $R $f default ogsks A0 >/dev/null 2>&1
  log "$f A1"; $R $f strong ogsks A1 >/dev/null 2>&1
  log "$f A2"; ZEROS3_AUTH_PACKED_OUTPUTS=1 BIN=$M1 $R $f strong ogsks A2 >/dev/null 2>&1
  log "$f A3"; ZEROS3_AUTH_PACKED_OUTPUTS=1 BIN=$M1 $R $f default ogs A3 >/dev/null 2>&1
  log "$f A4"; ZEROS3_AUTH_PACKED_OUTPUTS=1 ZEROS3_ARCHIVE_EXPLICIT_HEADERS=1 BIN=$M1 $R $f strong ogs A4 >/dev/null 2>&1
  log "$f A5"; ZEROS3_AUTH_PACKED_OUTPUTS=1 BIN=$M1 $R $f strong oPgs A5 >/dev/null 2>&1
done
log "ext"; /home/user/f32/venv/bin/python -I /home/user/f32/stage/code/ext32.py /home/user/f32/data/c-*.tsv > /home/user/f32/stage/raw/ext.heldout.txt 2>&1
log "done"
