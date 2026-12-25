#!/bin/bash
set -eu
W="$1";G="$2";Q="$W/packcodec1512-study";D="$W/fixture-tmp-1512/src";S="$W/fixture-tmp-1512-stock/src";B=/tmp/zs-runtime1512/testbin
export ZEROS3_1512_GOROOT="$(dirname "$G")" ZEROS3_1512_ARM64=/tmp/zs-runtime1511/arm64-local PATH="$G:$PATH" GOTOOLCHAIN=local GOPROXY=off GOMAXPROCS=2 GOGC=35 GOCACHE=/tmp/zs135-gocache GOTMPDIR=/tmp/zs-runtime1512 TMPDIR=/tmp/zs-runtime1512
set +e
for a in stock candidate;do
 if [ "$a" = stock ];then cd "$S";else cd "$D";fi
 go test -c -o "$B-$a" *.go > "$Q/build-$a.txt" 2>&1;r=$?;echo "$r" > "$Q/build-$a.exit";[ "$r" = 0 ]||exit "$r"
done
for rep in 0 1;do
 if [ "$rep" = 0 ];then arms="stock candidate";else arms="candidate stock";fi
 for a in $arms;do
  ZEROS3_1512_ENGINE="$a" GOGC=90 "$B-$a" -test.run '^TestBacklogPackCodec1512$' -test.v -test.timeout=10m > "$Q/run-$rep-$a.txt" 2>&1;r=$?;echo "$r" > "$Q/run-$rep-$a.exit";[ "$r" = 0 ]||exit "$r"
 done
done
rm -f "$B-stock" "$B-candidate"
