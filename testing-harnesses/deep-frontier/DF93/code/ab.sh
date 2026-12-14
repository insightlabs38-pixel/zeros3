#!/usr/bin/env bash
# DF93 interleaved A/B with an A/A copy of the base arm. Usage:
#   ab.sh OUT ROUNDS TEST 'ENV1' 'ENV2' ...   (binaries $SP/pin.test and $SP/cand.test, built with -tags df93lab)
# Each round runs base, cand and base-again (A/A) in a rotated order for every env set.
set -u
out=$1 rounds=$2 test=$3; shift 3
SP=${SP:-/tmp/claude-0/df93/ab}
for r in $(seq 1 "$rounds"); do
  for envset in "$@"; do
    arms=(pin cand pinAA); k=$(( (r - 1) % 3 ))
    for i in 0 1 2; do
      arm=${arms[$(( (i + k) % 3 ))]}; bin=$SP/${arm%AA}.test
      env $envset "$bin" -test.count=1 -test.v -test.run "^${test}\$" -test.timeout 60m 2>&1 |
        grep '^DF93' | sed "s/^DF93 /DF93 round=$r arm=$arm env=[${envset// /,}] /" >> "$out"
    done
  done
done
