#!/usr/bin/env bash
# DF100 interleaved A/B with an A/A copy of the pin. Usage:
#   SP=dir ab.sh OUT ROUNDS TEST 'ENV1' 'ENV2' ...   (binaries $SP/pin.test and $SP/cand.test, -tags df100lab)
# Each round runs pin, cand and pin-again (A/A) in a rotated order for every env set, one at a time.
set -u
out=$1 rounds=$2 test=$3; shift 3
for r in $(seq 1 "$rounds"); do
  for envset in "$@"; do
    arms=(pin cand pinAA); k=$(( (r - 1) % 3 ))
    for i in 0 1 2; do
      arm=${arms[$(( (i + k) % 3 ))]}; bin=$SP/${arm%AA}.test
      env $envset "$bin" -test.count=1 -test.v -test.run "^${test}\$" -test.timeout 60m 2>&1 |
        grep -E '^DF100|FAIL|panic' | sed "s/^DF100 /DF100 round=$r arm=$arm env=[${envset// /,}] /" >> "$out"
    done
  done
done
