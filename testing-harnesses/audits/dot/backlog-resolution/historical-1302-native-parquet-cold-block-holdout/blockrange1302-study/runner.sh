#!/bin/bash
set -e
W="$1";G="$2";Q="$W/blockrange1302-study";D="$W/fixture-tmp-1302/src";B=/tmp/zs-runtime1302/testbin
export ZS_1302_INPUTS="$W/range1302-fixtures/source_rows_none.parquet:$W/range1302-fixtures/source_rows_zstd.parquet:$W/range1302-fixtures/pa_index.parquet" PATH="$G:$PATH" GOTOOLCHAIN=local GOPROXY=off GOMAXPROCS=2 GOGC=35 GOCACHE=/tmp/zs135-gocache GOTMPDIR=/tmp/zs-runtime1302 TMPDIR=/tmp/zs-runtime1302
git hash-object "$D/zeros3.go" > "$Q/engine.txt"
set +e
(cd "$D";go test -c -o "$B" *.go) > "$Q/build.txt" 2>&1;r=$?;echo "$r" > "$Q/build.exit";[ "$r" = 0 ]||exit "$r"
(cd "$D";GOGC=90 "$B" -test.run '^TestBacklogNativeBlockRange1302$' -test.v -test.timeout=20m) > "$Q/panel.txt" 2>&1;r=$?;echo "$r" > "$Q/panel.exit";rm -f "$B";exit "$r"
