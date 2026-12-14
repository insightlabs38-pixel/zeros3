#!/bin/bash
# heldout2.sh: amendment 2 arm A6 (default policy + model range reads), after heldout.sh finishes.
L=/home/user/f32/stage/raw/runs/heldout.log
log() { echo "$(date -u +%T) $*" >> $L; }
for f in c-model; do
  log "$f A6"; ZEROS3_MODEL_RANGES=1 BIN=/home/user/f32/bin/f32lab.m2.test /home/user/f32/stage/code/run1.sh $f default ogsks A6 >/dev/null 2>&1
done
log "done2"
