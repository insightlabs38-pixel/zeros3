#!/bin/sh
# Interleaved fresh-process A/B of the DF92 lab trace. Usage: ab.sh OUT REPS FIXTURE N [extra env...]
# Arms: base (pin 9bbd2c9e + lab), cand, cand2 (an A/A copy of cand). Binaries in $BIN (built with -tags df92lab).
out=$1; reps=$2; fix=$3; n=$4; shift 4
for r in $(seq 1 "$reps"); do
  for arm in base cand cand2; do
    env "$@" DF92_NOWALK=1 DF92_FIXTURE="$fix" DF92_N="$n" "$BIN/$arm.test" -test.run 'TestDF92LabTrace$' -test.v -test.timeout 60m 2>&1 |
      grep DF92ROW | sed "s/^DF92ROW /$arm $r /" >> "$out"
  done
done
