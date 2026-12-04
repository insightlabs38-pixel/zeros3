#!/bin/bash
# F18 external controls on dev, then the severe-finding rechecks (sequential, nothing else running).
cd "$(dirname "$0")/.."
python3 -I code/controls.py corpus dev raw/controls-dev.jsonl /tmp/claude-0/s/528938773551/scratchpad/ctl-work
code/restic_lane.sh ext/restic $PWD/corpus dev /tmp/claude-0/s/528938773551/scratchpad/restic-work raw/restic-dev.jsonl
code/recheck_severe.sh bin/zeros3-base /home/user/wt/pub/testing-harnesses/audits /tmp/claude-0/s/528938773551/scratchpad/recheck raw/recheck-severe-48f26a3.log
echo CONTROLS-DONE
