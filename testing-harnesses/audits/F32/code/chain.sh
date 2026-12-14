#!/bin/bash
# chain.sh: after the frozen queue logs "done", run A6 (heldout2.sh), then the A/A noise repeat, then mark done2.
L=/home/user/f32/stage/raw/runs/heldout.log
log() { echo "$(date -u +%T) $*" >> $L; }
while ! grep -qE '^[0-9:]+ done$' $L; do sleep 30; done
sed '/^log "done2"$/d' stage/code/heldout2.sh | bash
log "c-gotgz A2aa (A/A repeat of A2)"; ZEROS3_AUTH_PACKED_OUTPUTS=1 BIN=/home/user/f32/bin/f32lab.m1.test stage/code/run1.sh c-gotgz strong ogsks A2aa >/dev/null 2>&1
log "done2"
