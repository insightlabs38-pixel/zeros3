#!/bin/bash
W="$1";G="$2";P="$W/zstdlevel1045-study";D=/tmp/zs-zstdlevel1045-src;B="$W/fixture-tmp-1045/run.test"
export PATH="$G:$PATH" GOTOOLCHAIN=local GOPROXY=off GOMAXPROCS=2 GOGC=35 GOCACHE=/tmp/zs135-gocache ZEROS3_BACKLOG_1045_ROOT="$W"
find /tmp/zs135-gocache -type f -name '*-d' -size +1M -mmin +1 -delete
git hash-object "$D/zeros3.go">"$P/engine.txt"
(cd "$D";go test -c -o "$B" *.go)>"$P/build.txt" 2>&1;r=$?;echo "$r">"$P/build.exit";test "$r" = 0 || exit "$r"
(cd "$D";TMPDIR="$W/fixture-tmp-1045" GOGC=90 "$B" -test.run '^TestBacklogZstdLevel1045$' -test.v -test.timeout=12m)>"$P/panel.txt" 2>&1;r=$?;echo "$r">"$P/panel.exit";rm -f "$B";exit "$r"
