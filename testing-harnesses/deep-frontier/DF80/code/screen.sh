#!/usr/bin/env bash
# screen.sh OUT VARIANT=BIN... : regimes x lanes, variants interleaved per lane.
set -u
HERE=$(cd "$(dirname "$0")" && pwd); OUT=$1; shift
REGIMES=${REGIMES:-"2:1000 80:100 80:1000"}
LANES=${LANES:-"recall verifydeep whole sparse clustered range"}
REPS=${REPS:-1}
for rep in $(seq $REPS); do for rg in $REGIMES; do rtt=${rg%:*}; bw=${rg#*:}; for l in $LANES; do for vb in "$@"; do
  v=${vb%%=*}; b=${vb#*=}
  "$HERE/lane.sh" "${PFX:-s}-$rtt-$bw-$l-$v-r$rep" "$b" $l $rtt $bw >>"$OUT" 2>>"$OUT.err"
done; done; done; done
echo DONE >>"$OUT"
