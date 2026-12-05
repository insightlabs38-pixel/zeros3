#!/bin/bash
# DF39 Phase C A/B: incumbent (engine at INC_REV, today's test file) vs candidate (working tree), interleaved.
# usage: holdout.sh OUTDIR "seed,scale ..." REPS     (from the repository root; nothing else may run meanwhile)
set -eu
out=$1; specs=$2; reps=${3:-3}; inc=${INC_REV:-2fad4a4d}
mkdir -p "$out"; w=$(mktemp -d)
git worktree add -q --detach "$w/inc" "$inc"
cp zeros3_df39_test.go "$w/inc/"
(cd "$w/inc" && go test -c -o "$w/inc.test" .)
go test -c -o "$w/cand.test" .
sha256sum zeros3.go "$w/inc/zeros3.go" > "$out/engines.txt"
for spec in $specs; do
  for r in $(seq 1 "$reps"); do
    for arm in inc cand; do
      ZEROS3_DF39_PROFILE=$spec "$w/$arm.test" -test.run '^TestDF39IntegratedProfile$' -test.v -test.count=1 \
        > "$out/$arm-$spec-r$r.txt" 2>&1 || echo "FAIL $arm $spec $r" >> "$out/failures.txt"
    done
  done
done
git worktree remove --force "$w/inc"; rm -rf "$w"
