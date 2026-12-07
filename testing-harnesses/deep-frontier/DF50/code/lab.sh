#!/bin/sh
# usage: code/lab.sh OUT.json [families]; run from the repository root
set -e
cp testing-harnesses/deep-frontier/DF50/code/zeros3_df50lab_test.go.txt zeros3_df50lab_test.go
trap 'rm -f zeros3_df50lab_test.go' EXIT
ZEROS3_DF50_LAB=1 ZEROS3_DF50_OUT="$1" ZEROS3_DF50_FAMS="$2" GOMAXPROCS=${GOMAXPROCS:-2} \
  go test -count=1 -run '^TestDF50Lab$' -v -timeout 60m . 2>&1 | grep -v '^=== RUN'
