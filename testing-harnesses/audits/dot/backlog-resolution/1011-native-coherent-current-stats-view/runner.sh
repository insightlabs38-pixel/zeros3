#!/bin/bash
W="$1";G="$2";P="$W/statsview1011-study";D=/tmp/zs-statsview1011-src;B="$W/fixture-tmp-1011/run.test"
export PATH="$G:$PATH" GOTOOLCHAIN=local GOPROXY=off GOMAXPROCS=2 GOGC=35 GOCACHE=/tmp/zs135-gocache ZEROS3_BACKLOG_1011_ROOT="$W"
find /tmp/zs135-gocache -type f -name '*-d' -size +1M -mmin +1 -delete
git hash-object "$D/zeros3.go">"$P/engine.txt"
(cd "$D";go test -c -o "$B" *.go)>"$P/build.txt" 2>&1;r=$?;echo "$r">"$P/build.exit";test "$r" = 0 || exit "$r"
for mode in small wide;do small="";test "$mode" != small || small=1;(cd "$D";TMPDIR="$W/fixture-tmp-1011" GOGC=90 ZEROS3_1011_SMALL="$small" "$B" -test.run '^TestBacklogStatsView1011$' -test.v -test.timeout=20m)>"$P/$mode.txt" 2>&1;r=$?;echo "$r">"$P/$mode.exit";test "$r" = 0 || break;done
rm -f "$B";exit "$r"
