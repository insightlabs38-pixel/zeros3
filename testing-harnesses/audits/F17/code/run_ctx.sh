#!/bin/bash
# Track A matrices + solves for the given family specs.
for spec in "$@"; do
  name=${spec%%=*}
  F17_CORPUS=${CORPUS:-/home/user/f17/corpus} F17_MANIFEST=${MANIFEST:-manifest-dev.tsv} F17_DIR=${DIR:-/home/user/f17/ctx} F17_FAMILY=$spec F17_MODE=matrix F17_OUT=${RAW:-/home/user/f17/raw}/ctx-matrix.jsonl \
    /home/user/f17/bin/f17ctx.test -test.run TestF17Ctx -test.count=1 -test.timeout 0 2>&1 | tail -1
  /home/user/f17/venv/bin/python /home/user/wt/audit/testing-harnesses/audits/F17/code/ufl.py ${DIR:-/home/user/f17/ctx}/$name ${RAW:-/home/user/f17/raw}/ctx-solve.jsonl 1,2,4,8
done
