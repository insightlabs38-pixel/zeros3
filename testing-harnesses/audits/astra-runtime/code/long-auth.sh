#!/bin/bash
# Test admitted reconstructions and the retire-all lane over actual HTTP.
set -euo pipefail
export PRIME_LONG=1 OBSERVE_LONG=1
for arm in C D; do
 if [[ $arm == C ]]; then bin=$1; else bin=$2; fi
 echo "arm=$arm HOLD=0 NOTRACE=0 AUTH=1 PRIME_LONG=1"
 AUTH=1 CASES='hist4/0/1/32 hist3/0/3/48' "$bin" -test.run '^TestAstraLab$'
 echo "arm=$arm HOLD=0 NOTRACE=0 AUTH=0 PRIME_LONG=1 RETIRED=1"
 ZEROS3_G1_RETIRE_ALL=1 CASES='bulk/0/1/12 medium/0/3/30' "$bin" -test.run '^TestAstraLab$'
done
