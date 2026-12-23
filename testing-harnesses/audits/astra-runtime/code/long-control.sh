#!/bin/bash
# No injection. 17,142,188 bytes exceeds half the cache so the executable
# follows the same pipeline but bypasses both versions of openLong.
set -euo pipefail
unset PRIME_LONG AUTH HOLD NOTRACE
export OBSERVE_LONG=1
export CASES='exe/0/1/24 bulk/0/1/96'
for arm in D C C D C D D C; do
 if [[ $arm == C ]]; then bin=$1; else bin=$2; fi
 echo "arm=$arm HOLD=0 NOTRACE=0 AUTH=0 PRIME_LONG=0"
 "$bin" -test.run '^TestAstraLab$'
done
