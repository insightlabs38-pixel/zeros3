#!/bin/bash
# DF233 lab, same host, arms interleaved: lab.sh WORK PIN_TEST_BIN NEW_TEST_BIN OUT ROUNDS
# Builds: go test -c -tags df233lab (zeros3_df233_lab_test.go copied into a worktree of the pin, and in this tree).
set -euo pipefail
W=$1 PIN=$2 NEW=$3 OUT=$4 R=$5
for r in $(seq "$R"); do
  for arm in pin new new-again pin-again; do
    bin=$NEW; case $arm in pin*) bin=$PIN;; esac
    DF233_LAB_WORK=$W DF233_LAB_ARM=$arm DF233_LAB_ROUNDS=1 DF233_LAB_OUT=$OUT "$bin" -test.run '^TestDF233Lab$' -test.timeout 1h >/dev/null
  done
done
