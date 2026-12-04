#!/bin/bash
# Track A holdout: matrix, solves (M=1,2,4,8), then the decode-verified evaluator on the ruled tags
cd /home/user/f17/bin
export F17_CORPUS=/home/user/f17/holdout F17_MANIFEST=manifest-holdout.tsv F17_DIR=/home/user/f17/ctxh
for spec in "$@"; do
  k=1; case "$spec" in H17-json|H17-mix*) k=2;; esac
  fam=${spec%%=*}
  F17_EVERY_K=$k F17_MODE=matrix F17_FAMILY="$spec" F17_OUT=/home/user/f17/raw/holdout/ctx-matrix.jsonl ./f17ctx2.test -test.run TestF17Ctx -test.count=1 -test.timeout 0 2>&1 | tail -1
  /home/user/f17/venv/bin/python /home/user/wt/audit/testing-harnesses/audits/F17/code/ufl.py $F17_DIR/$fam /home/user/f17/raw/holdout/ctx-solve.jsonl 1,2,4,8
  F17_EVERY_K=$k F17_MODE=eval F17_FAMILY="$spec" F17_TAGS=none,engine,cover,km16,milp F17_OUT=/home/user/f17/raw/holdout/ctx-eval.jsonl ./f17ctx2.test -test.run TestF17Ctx -test.count=1 -test.timeout 0 2>&1 | tail -1
done
