#!/bin/bash
W="$1";G="$2";P="$W/ftedges854-study";D=/tmp/zs-ftedges854-src;B=/tmp/zs-ftedges854.test
export PATH="$G:$PATH" GOTOOLCHAIN=local GOPROXY=off GOMAXPROCS=2 GOGC=35 GOCACHE=/tmp/zs135-gocache ZEROS3_BACKLOG_854_ROOT="$W" ZEROS3_BACKLOG_854_MODEL=/tmp/zs-qwen572/base-subset.safetensors
(cd "$D";go test -c -o "$B" *.go)> "$P/build.txt" 2>&1;r=$?;echo "$r">"$P/build.exit"
if [ "$r" = 0 ];then (cd "$D";TMPDIR="$W/fixture-tmp-854" GOGC=90 "$B" -test.run '^TestBacklogFTEdges854$' -test.v -test.timeout=15m)> "$P/panel.txt" 2>&1;r=$?;echo "$r">"$P/panel.exit";fi
rm -f "$B";exit "$r"
