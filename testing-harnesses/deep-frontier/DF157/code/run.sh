#!/bin/bash
# run.sh FAMILY MODE "ARMS" : builds the lab binary once ($S/lab.test) and runs the arms. S: scratch, PIN and NEW: binaries.
R=$(git rev-parse --show-toplevel); cd "$R"
if [ ! -x "$S/lab.test" ]; then
  cp testing-harnesses/deep-frontier/DF157/code/zeros3_df157lab_test.go.txt zeros3_df157lab_test.go
  go test -tags df157lab -c -o "$S/lab.test" . ; rm -f zeros3_df157lab_test.go
fi
mkdir -p "$S/lab"
DF157_DIR=$S/lab DF157_FAMILY=$1 DF157_MODE=$2 DF157_ARMS=$3 DF157_NEW=$NEW DF157_PIN=$PIN DF157_OUT=${OUT:-$S/lab/out.jsonl} "$S/lab.test" -test.v -test.timeout 900s -test.run '^TestDF157Lab$' 2>&1 | grep -vE '^=== '
