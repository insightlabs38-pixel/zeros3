#!/bin/bash
set -e
W="$1";G="$2";Q="$W/filecatalog1339-study";D="$W/fixture-tmp-1339/src";B=/tmp/zs-runtime1339/testbin
export ZEROS3_DF187_SOURCE=/tmp/zs-base187/zeros3.go PATH="$G:$PATH" GOTOOLCHAIN=local GOPROXY=off GOMAXPROCS=2 GOGC=35 GOCACHE=/tmp/zs135-gocache GOTMPDIR=/tmp/zs-runtime1339 TMPDIR=/tmp/zs-runtime1339
git hash-object "$D/zeros3.go" > "$Q/engine.txt"
set +e
(cd "$D";go test -c -o "$B" *.go) > "$Q/build.txt" 2>&1;r=$?;echo "$r" > "$Q/build.exit";[ "$r" = 0 ]||exit "$r"
(cd "$D";GOGC=90 "$B" -test.run '^TestBacklogFileCatalog1339$' -test.v -test.timeout=12m) > "$Q/panel.txt" 2>&1;r=$?;echo "$r" > "$Q/panel.exit";rm -f "$B";exit "$r"
