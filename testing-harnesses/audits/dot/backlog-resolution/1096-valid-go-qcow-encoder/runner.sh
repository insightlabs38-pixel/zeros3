#!/bin/bash
set -e
W="$1";G="$2";P="$W/qcowgo1096-study";D=/tmp/zs-qcowgo1096-corpus
export PATH="$G:$PATH" GOTOOLCHAIN=local GOPROXY=off GOMAXPROCS=2 GOGC=90 GOCACHE=/tmp/zs135-gocache
go run "$P/generate.go" /tmp/zs-imageformats1088/ext2.raw "$D" >"$P/go.txt" 2>"$P/go.err"
PYTHONPATH=/tmp/zs-imageformats1088/python python "$P/wrap.py" /tmp/zs-imageformats1088 "$D" >"$P/receipts.json" 2>"$P/wrap.err"
echo 0 >"$P/run.exit"
