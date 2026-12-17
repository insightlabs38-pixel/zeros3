#!/bin/bash
# flake.sh N : TestB4InFlightPutAcrossPass under the G1 hook with 2 CPU hogs, alternating DF43/DF44 binaries
S=/tmp/claude-0/-home-user-zeros3/585ef5a8-cc8a-5b6b-b24e-184627f8ce80/scratchpad
( while true; do :; done ) & h1=$!; ( while true; do :; done ) & h2=$!
for i in $(seq 1 $1); do for e in base cand; do
  if ZEROS3_G1_RETIRE_ALL=1 $S/q-$e.test -test.run '^TestB4InFlightPutAcrossPass$' -test.count=1 >/dev/null 2>&1; then echo "$e pass"; else echo "$e fail"; fi
done; done
kill $h1 $h2
