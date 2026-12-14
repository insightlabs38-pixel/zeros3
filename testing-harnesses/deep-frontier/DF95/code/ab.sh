#!/bin/sh
# DF95 interleaved end-to-end A/B: fresh process per run, cold AuthorityOptimize with apply, then a warm pass.
out=$1; reps=$2; shift 2
for set in "$@"; do for r in $(seq 1 $reps); do for arm in ${ARMS:-base cand}; do
  o=$(DF95_APPLY=1 DF95_WARM=1 DF95_MANIFEST=$FAM/$set/manifest.tsv ./$arm.test -test.run '^TestDF95SolverLab$' 2>&1)
  printf '%s\t%s\t%s\t%s\t%s\tpass=%s\n' "$set" "$r" "$arm" "$(printf '%s\n' "$o" | grep '^DF95OPT' | cut -f2-)" "$(printf '%s\n' "$o" | grep '^DF95WARM' | cut -f2- | sed 's/^/warm_/;s/\t/\twarm_/g')" "$(printf '%s\n' "$o" | grep -c '^PASS')" >> $out
done; done; done
