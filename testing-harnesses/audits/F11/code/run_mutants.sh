#!/bin/bash
# run_mutants.sh WORKTREE OUTDIR: for each mutation diff, build the root test binary with it applied, run the
# guarding test, record whether the test fails (it must), then restore the pristine tree.
set -u
W=$1; OUT=$2; M=/home/user/f11code/mut; mkdir -p "$OUT"
declare -A RUN=(
  [M1_residual_ignores_ablation]='^TestDF16DefaultEnvelopeUnchanged$'
  [M2_eio_write_transient]='^TestFB01WriterRollback$'
  [M3_failed_rollback_transient]='^TestFB01WriterRollback$'
)
for m in ${ONLY:-M1_residual_ignores_ablation M2_eio_write_transient M3_failed_rollback_transient}; do
  cd "$W" && git checkout -q -- . && git apply "$M/$m.diff" || { echo "$m: apply failed"; continue; }
  go test -c -o "$OUT/$m.test" . > "$OUT/$m.build.log" 2>&1 || { echo "$m: build failed"; continue; }
  git checkout -q -- .
  ( cd "$W" && timeout 900 "$OUT/$m.test" -test.run "${RUN[$m]}" -test.count=1 -test.v > "$OUT/$m.log" 2>&1 ); rc=$?
  { echo "mutation: $m (diff: code/mutants/$m.diff, base e8e86c5)"; echo "guard: go test -run '${RUN[$m]}'"; echo "exit: $rc (nonzero = mutant killed)";
    grep -E '^\s*(--- FAIL|--- PASS|FAIL|ok|PASS)|zeros3_.*_test.go:[0-9]+:' "$OUT/$m.log" | head -12; } > "$OUT/$m.txt"
  rm -f "$OUT/$m.test"
  echo "$m rc=$rc"
done
cd "$W" && git checkout -q -- . && git status --short
