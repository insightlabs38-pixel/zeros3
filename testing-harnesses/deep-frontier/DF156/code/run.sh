#!/bin/sh
# run.sh BINARY OUT.jsonl TARS_DIR life|fg ROUND...   (build first: run.sh build BINARY)
# TARS_DIR holds one directory per project with one `git archive` tar per release, in order.
set -e
if [ "$1" = build ]; then
  cp testing-harnesses/deep-frontier/DF156/code/zeros3_df156lab_test.go.txt zeros3_df156lab_test.go
  trap 'rm -f zeros3_df156lab_test.go' EXIT
  go test -tags df156lab -c -o "$2" .
  exit
fi
bin=$1; export LAB_OUT=$2; dir=$3; what=$4; shift 4
for r in "$@"; do
  export LAB_ROUND=$r
  if [ "$what" = fg ]; then $bin -test.run 'TestDF156LabForeground$' -test.timeout 10m; continue; fi
  LAB_KIND=${KIND:-tags} LAB_TARS=$dir $bin -test.run 'TestDF156LabLife$' -test.timeout 30m
done
