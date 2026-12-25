#!/bin/bash
W="$1";G="$2";P="$W/vollog847-recycled-holdout";D=/tmp/zs-vollog847-src;B=/tmp/zs-vollog847.test
export PATH="$G:$PATH" GOTOOLCHAIN=local GOPROXY=off GOMAXPROCS=2 GOGC=35 GOCACHE=/tmp/zs135-gocache ZEROS3_BACKLOG_847_ROOT="$W"
(cd "$D";go test -c -o "$B" *.go)> "$P/build.txt" 2>&1;r=$?;echo "$r">"$P/build.exit"
if [ "$r" = 0 ];then (cd "$D";TMPDIR="$W/fixture-tmp-847" GOGC=90 "$B" -test.run '^TestBacklogVolLog847ActualRecycledTail$' -test.v -test.timeout=20m)> "$P/panel.txt" 2>&1;r=$?;echo "$r">"$P/panel.exit";fi
exit "$r"
