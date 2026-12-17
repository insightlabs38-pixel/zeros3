#!/bin/bash
# DF43 frozen holdout driver (FROZEN.md). From the repository root at the candidate commit; nothing else may run.
# usage: h43.sh OUTDIR
set -eu
out=$1; inc=cc44a306319c09426a898e357ee615a8e99308fa; reps=3
R=testing-harnesses/deep-frontier/DF43/code/run1.py
mkdir -p "$out"; w=$(mktemp -d)
git worktree add -q --detach "$w/inc" "$inc"
(cd "$w/inc" && go test -c -o "$w/inc.test" .)
go test -c -o "$w/cand.test" .
cp testing-harnesses/deep-frontier/DF43/code/zeros3_df43lab_test.go . && go test -tags df43lab -c -o "$w/lab.test" . ; rm -f zeros3_df43lab_test.go
sha256sum zeros3.go "$w/inc/zeros3.go" "$w/inc.test" "$w/cand.test" "$w/lab.test" > "$out/identities.txt"
go version >> "$out/identities.txt"; nproc >> "$out/identities.txt"
run() { # lane spec rep extra-env...
  local lane=$1 spec=$2 r=$3; shift 3
  for arm in inc cand; do
    python3 "$R" "$out/$lane-$arm-$spec-r$r.json" "$w/$arm.test" "$spec" "$@" > /dev/null || echo "FAIL $lane $arm $spec $r" >> "$out/failures.txt"
  done
}
for r in $(seq 1 $reps); do
  for spec in 4301,1 4302,1 4303,1 4304,2; do run main "$spec" "$r"; done
  run p1 4305,1 "$r" GOMAXPROCS=1
  run ml 4306,1 "$r" GOMEMLIMIT=400MiB
done
for arm in inc cand; do
  for r in 1 2; do ZEROS3_DF38_SCALE=1 "$w/$arm.test" -test.run '^TestDF38MetadataScale$' -test.count=1 > "$out/e5-$arm-r$r.txt" 2>&1 || echo "FAIL e5 $arm $r" >> "$out/failures.txt"; done
done
for seed in 4307 4308; do
  ZEROS3_DF43_MERGE=$seed "$w/lab.test" -test.run '^TestDF43MergeLab$' -test.count=1 > "$out/merge-$seed.txt" 2>&1 || echo "FAIL merge $seed" >> "$out/failures.txt"
done
git worktree remove --force "$w/inc"; rm -rf "$w"
