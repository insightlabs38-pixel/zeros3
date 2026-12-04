#!/bin/bash
# F18 dev: estimate-gated trial encodes (research patch, zeros3-gate) vs the knob lanes; no soft limit.
cd "$(dirname "$0")/.."
R="F18_READTEST=$PWD/bin/f18.test,F18_CORPUS=$PWD/corpus,F18_SPLIT=dev,F18_READ_REPEAT=3,GOMEMLIMIT=off,F18_KEEP_STDERR=1"
code/run_matrix.sh bin/zeros3-gate stores/dev-ingest raw/matrix-gate.jsonl \
  "g-default|$R|" \
  "g-est1|$R,ZEROS3_F18_GATE=est1|" \
  "g-est2|$R,ZEROS3_F18_GATE=est2|" \
  "g-loc|$R,ZEROS3_F18_GATE=loc|" \
  "g-loc32|$R|-locality 32" \
  "g-est1-loc32|$R,ZEROS3_F18_GATE=est1|-locality 32" \
  "g-est2-loc32|$R,ZEROS3_F18_GATE=est2|-locality 32"
echo GATE-DONE
