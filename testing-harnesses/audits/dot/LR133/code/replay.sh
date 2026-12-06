#!/usr/bin/env bash
# Build lab.test from the published Go module and layout_with_cold_test.go.txt.
# Use the MA201 selected source plus engine_budget_test.go.txt for the native checks.
set -euo pipefail
p=${1:?binary directory};export LR133_ROOT=${2:?ext4 scratch directory}
export GOMAXPROCS=2 GOGC=73
for page in 16384 4096 65536;do for profile in dense stripe-local strided random;do for seed in 2027 91313;do
 LR133_REPS=3 LR133_COLD=0 LR133_PAGE=$page LR133_PATTERN=$profile LR133_SEED=$seed LR133_WORKERS=1 "$p/lab.test" -test.run '^TestLR133$' -test.v >"$p/final-$page-$profile-$seed.log" 2>&1
done;done;done
for profile in dense stripe-local strided random;do
 LR133_REPS=3 LR133_COLD=0 LR133_PAGE=16384 LR133_PATTERN=$profile LR133_SEED=491 LR133_WORKERS=4 "$p/lab.test" -test.run '^TestLR133$' -test.v >"$p/confirm-$profile.log" 2>&1
 for seed in 2027 91313;do
  LR133_REPS=2 LR133_COLD=1 LR133_PAGE=16384 LR133_PATTERN=$profile LR133_SEED=$seed LR133_WORKERS=4 "$p/lab.test" -test.run '^TestLR133$' -test.v >"$p/cold-$profile-$seed.log" 2>&1
 done
done
