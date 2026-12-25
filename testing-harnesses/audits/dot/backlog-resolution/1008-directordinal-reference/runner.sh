#!/bin/bash
W="$1";G="$2";P="$W/directordinal1008-study";D=/tmp/zs-directordinal1008-src;B="$W/fixture-tmp-1008/run.test"
export PATH="$G:$PATH" GOTOOLCHAIN=local GOPROXY=off GOMAXPROCS=2 GOGC=35 GOCACHE=/tmp/zs135-gocache ZEROS3_BACKLOG_1008_ROOT="$W"
find /tmp/zs135-gocache -type f -name '*-d' -size +1M -mmin +1 -delete
git hash-object "$D/zeros3.go">"$P/engine.txt"
(cd "$D";go test -c -o "$B" *.go)>"$P/build.txt" 2>&1;r=$?;echo "$r">"$P/build.exit";test "$r" = 0 || exit "$r"
for mode in many shared;do (cd "$D";TMPDIR="$W/fixture-tmp-1008" GOGC=90 ZEROS3_1008_MODE="$mode" "$B" -test.run '^TestBacklogDirectOrdinal1008$' -test.v -test.timeout=20m)>"$P/$mode.txt" 2>&1;r=$?;echo "$r">"$P/$mode.exit";test "$r" = 0 || break;done
rm -f "$B";exit "$r"
