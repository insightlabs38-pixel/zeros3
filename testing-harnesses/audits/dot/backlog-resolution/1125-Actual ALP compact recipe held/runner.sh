#!/bin/bash
W="$1";G="$2";P="$W/alprecipe1125-study";D="$W/fixture-tmp-1125/src";B="$W/fixture-tmp-1125/testbin"
export GOTMPDIR="$W/fixture-tmp-1125/gotmp" PATH="$G:$PATH" GOTOOLCHAIN=local GOPROXY=off GOMAXPROCS=2 GOGC=35 GOCACHE=/tmp/zs135-gocache ZEROS3_BACKLOG_1120_FIXTURE="$W/alp1120-study/corpus/alp_extended.zstd.parquet"
find /tmp/zs135-gocache -type f -name '*-d' -size +1M -mmin +1 -delete
git hash-object "$D/zeros3.go">"$P/engine.txt"
(cd "$D";go test -c -o "$B" *.go)> "$P/build.txt" 2>&1;r=$?;echo "$r">"$P/build.exit";test "$r" = 0 || exit "$r"
(cd "$D";TMPDIR=/tmp GOGC=90 "$B" -test.run '^TestBacklogALPRecipe1125$' -test.v -test.timeout=10m)> "$P/panel.txt" 2>&1;r=$?;echo "$r">"$P/panel.exit";rm -f "$B";exit "$r"
