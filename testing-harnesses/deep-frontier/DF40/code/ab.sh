#!/bin/bash
# DF40 A/B: incumbent (DF39 engine at INC_REV with this tree's profile test) vs candidate (this tree), interleaved.
# usage (repository root, idle machine): ab.sh OUTDIR REPS "input|seed ..."
#   input: a directory of files or synth:N:SIZE:SEED; seed: the workload seed.
set -eu
out=$1; reps=$2; specs=$3; inc=${INC_REV:-a87a40f288f58495b4ec8049522ff31cd2fb4d43}
mkdir -p "$out"; w=$(mktemp -d)
git worktree add -q --detach "$w/inc" "$inc"
cp zeros3_df40_profile_test.go "$w/inc/"
(cd "$w/inc" && go test -c -o "$w/inc.test" .)
go test -c -o "$w/cand.test" .
sha256sum zeros3.go "$w/inc/zeros3.go" zeros3_df40_profile_test.go > "$out/engines.txt"
for spec in $specs; do
  input=${spec%|*}; seed=${spec##*|}
  for r in $(seq 1 "$reps"); do
    for arm in inc cand; do
      DF40_PROFILE=$input DF40_PROFILE_SEED=$seed DF40_PROFILE_DIR="$w/store" DF40_PROFILE_OUT="$out/$arm.jsonl" \
        "$w/$arm.test" -test.run '^TestDF40IntegratedProfile$' -test.v -test.count=1 -test.timeout 60m \
        > "$out/$arm-$(basename "$input")-$seed-r$r.txt" 2>&1 || echo "FAIL $arm $input $seed $r" >> "$out/failures.txt"
    done
  done
done
git worktree remove --force "$w/inc"; rm -rf "$w"
