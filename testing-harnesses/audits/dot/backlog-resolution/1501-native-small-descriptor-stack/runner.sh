#!/bin/bash
set -eu
W="$1";G="$2";Q="$W/repdescstack1501-study";D="$W/fixture-tmp-1501/src";S="$W/fixture-tmp-1501-stock/src";B=/tmp/zs-runtime1501/testbin
export ZEROS3_DF191_SOURCE=/tmp/zs-base191/zeros3.go PATH="$G:$PATH" GOTOOLCHAIN=local GOPROXY=off GOMAXPROCS=2 GOGC=35 GOCACHE=/tmp/zs135-gocache GOTMPDIR=/tmp/zs-runtime1501 TMPDIR=/tmp/zs-runtime1501
set +e
for arm in stock candidate; do
 if [ "$arm" = stock ]; then cd "$S"; else cd "$D"; fi
 go test -c -o "$B-$arm" *.go > "$Q/build-$arm.txt" 2>&1;r=$?;echo "$r" > "$Q/build-$arm.exit";[ "$r" = 0 ]||exit "$r"
done
for rep in 0 1; do
 if [ "$rep" = 0 ]; then arms="stock candidate"; else arms="candidate stock"; fi
 for arm in $arms; do
  ZEROS3_1501_ARM=$arm GOGC=90 "$B-$arm" -test.run '^TestBacklogRepDescStack1501$' -test.v -test.timeout=10m > "$Q/run-$rep-$arm.txt" 2>&1;r=$?;echo "$r" > "$Q/run-$rep-$arm.exit";[ "$r" = 0 ]||exit "$r"
 done
done
rm -f "$B-stock" "$B-candidate"
