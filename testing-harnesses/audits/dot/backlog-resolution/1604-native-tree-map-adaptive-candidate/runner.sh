#!/bin/bash
set -eu
W="$1";G="$2";Q="$W/tree1604-study";D="$W/fixture-tmp-1604-final/src";B=/tmp/zs-runtime1604/testbin
export PATH="$G:$PATH" GOTOOLCHAIN=local GOPROXY=off GOMAXPROCS=2 GOGC=35 GOCACHE=/tmp/zs135-gocache GOTMPDIR=/tmp/zs-runtime1604 TMPDIR=/tmp/zs-runtime1604
cd "$D";set +e
go test -c -o "$B" *.go > "$Q/build.txt" 2>&1;r=$?;echo "$r" > "$Q/build.exit";[ "$r" = 0 ]||exit "$r"
GOGC=90 "$B" -test.run '^TestBacklogTreeMapAdaptive1604$|^TestBacklogTreeMapPolicy1604$' -test.v -test.timeout=20m > "$Q/panel.txt" 2>&1;r=$?;echo "$r" > "$Q/panel.exit";rm -f "$B";exit "$r"
