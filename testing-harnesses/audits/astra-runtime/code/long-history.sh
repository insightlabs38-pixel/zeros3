#!/bin/bash
# Price the variable cost of missed admission with a common history.
# Both defaults and a single prior hint. The threshold stays native.
set -euo pipefail
export AUTH=1 OBSERVE_LONG=1 CASES='hist4/0/1/128 hist3/0/3/144'
unset PRIME_LONG HOLD NOTRACE
for phase in plain primed; do
 if [[ $phase == primed ]]; then export PRIME_LONG=1; fi
 for arm in D C C D; do
  if [[ $arm == C ]]; then bin=$1; else bin=$2; fi
  echo "arm=$arm HOLD=0 NOTRACE=0 AUTH=1 PRIME_LONG=${PRIME_LONG:-0}"
  "$bin" -test.run '^TestAstraLab$'
 done
done
