#!/bin/bash
W="$1";G="$2";P="$W/treebundle840-study";D=/tmp/zs-treebundle840-src;B=/tmp/zs-treebundle840.test
export PATH="$G:$PATH" GOTOOLCHAIN=local GOPROXY=off GOMAXPROCS=2 GOGC=35 GOCACHE=/tmp/zs135-gocache
(cd "$D";go test -c -o "$B" *.go)> "$P/build.txt" 2>&1;r=$?;echo "$r">"$P/build.exit"
if [ "$r" = 0 ];then
 fixture=$(mktemp -d "$W/treebundle840-fixture-XXXX")
 trap 'rm -rf -- "$fixture"' EXIT
 python "$P/prepare.py" "$W" "$fixture" >"$P/prepare.txt" 2>&1;r=$?;echo "$r">"$P/prepare.exit"
 if [ "$r" = 0 ];then (cd "$D";TMPDIR="$fixture" ZEROS3_840_FIXTURE_ROOT="$fixture" GOGC=90 "$B" -test.run '^TestBacklogTreeBundle840$' -test.v -test.timeout=20m)> "$P/panel.txt" 2>&1;r=$?;echo "$r">"$P/panel.exit";fi
fi
exit "$r"
