#!/bin/bash
W="$1";G="$2";P="$W/cacheidle1023-study";D=/tmp/zs-cacheidle1023-src;B="$W/fixture-tmp-1023/run.test"
export PATH="$G:$PATH" GOTOOLCHAIN=local GOPROXY=off GOMAXPROCS=2 GOGC=35 GOCACHE=/tmp/zs135-gocache ZEROS3_BACKLOG_1023_ROOT="$W"
find /tmp/zs135-gocache -type f -name '*-d' -size +1M -mmin +1 -delete
git hash-object "$D/zeros3.go">"$P/engine.txt"
(cd "$D";go test -c -o "$B" *.go)>"$P/build.txt" 2>&1;r=$?;echo "$r">"$P/build.exit";test "$r" = 0 || exit "$r"
(cd "$D";TMPDIR="$W/fixture-tmp-1023" GOGC=90 "$B" -test.run '^TestBacklogCacheIdle1023$' -test.v -test.timeout=30m)>"$P/panel.txt" 2>&1;r=$?;echo "$r">"$P/panel.exit";rm -f "$B";exit "$r"
