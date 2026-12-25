#!/bin/bash
set -eu
W="$1";G="$2";Q="$W/groupstage1509-study";D="$W/fixture-tmp-1509/src";S="$W/fixture-tmp-1509-stock/src";B=/tmp/zs-runtime1509/testbin
export ZEROS3_DF191_SOURCE=/tmp/zs-base191/zeros3.go PATH="$G:$PATH" GOTOOLCHAIN=local GOPROXY=off GOMAXPROCS=2 GOGC=35 GOCACHE=/tmp/zs135-gocache GOTMPDIR=/tmp/zs-runtime1509 TMPDIR=/tmp/zs-runtime1509
set +e
for a in stock candidate; do
 if [ "$a" = stock ];then cd "$S";else cd "$D";fi
 go test -c -o "$B-$a" *.go > "$Q/build-$a.txt" 2>&1;r=$?;echo "$r" > "$Q/build-$a.exit";[ "$r" = 0 ]||exit "$r"
done
for rep in 0 1;do
 if [ "$rep" = 0 ];then arms="stock candidate";else arms="candidate stock";fi
 for a in $arms;do
  ZEROS3_1509_ARM="$a" GOGC=90 "$B-$a" -test.run '^TestBacklogGroupStage1509$' -test.v -test.timeout=10m > "$Q/run-$rep-$a.txt" 2>&1;r=$?;echo "$r" > "$Q/run-$rep-$a.exit";[ "$r" = 0 ]||exit "$r"
 done
done
rm -f "$B-stock" "$B-candidate"
