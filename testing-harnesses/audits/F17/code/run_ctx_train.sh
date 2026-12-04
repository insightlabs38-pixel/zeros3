#!/bin/bash
# F17-I002 post-holdout exploratory: candidates trained on a 10% record sample (F17_TRAIN_FRAC), full matrix for scoring,
# sample-only opening rule, decode-verified eval of its assignment. usage: run_ctx_train.sh dev|hold FAMILY...
set -e
cd /home/user/f17/bin
set_env() { if [ "$1" = dev ]; then export F17_CORPUS=/home/user/f17/corpus F17_MANIFEST=manifest-dev.tsv; else export F17_CORPUS=/home/user/f17/holdout F17_MANIFEST=manifest-holdout.tsv; fi; }
lane=$1; shift; set_env $lane
export F17_DIR=/home/user/f17/ctxs F17_TRAIN_FRAC=${F17_TRAIN_FRAC:-0.1}
for spec in "$@"; do
  k=1; case "$spec" in H17-json|H17-mix*) k=2;; esac
  fam=${spec%%=*}
  F17_EVERY_K=$k F17_MODE=matrix F17_FAMILY="$spec" F17_OUT=/home/user/f17/raw/ctx-train-matrix.jsonl ./f17ctx5.test -test.run TestF17Ctx -test.count=1 -test.timeout 0 2>&1 | tail -1
  /home/user/f17/venv/bin/python /home/user/wt/audit/testing-harnesses/audits/F17/code/sampled_open.py /home/user/f17/raw/ctx-train-open.jsonl $F17_DIR/$fam
done
