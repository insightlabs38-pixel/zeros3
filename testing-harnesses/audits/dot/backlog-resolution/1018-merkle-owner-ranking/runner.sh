#!/bin/bash
W="$1";G="$2";P="$W/merklerank1018-study";D=/tmp/zs-merklerank1018-src;B="$W/fixture-tmp-1018/run.test"
export PATH="$G:$PATH" GOTOOLCHAIN=local GOPROXY=off GOMAXPROCS=2 GOGC=35 GOCACHE=/tmp/zs135-gocache ZEROS3_BACKLOG_1018_ROOT="$W"
find /tmp/zs135-gocache -type f -name '*-d' -size +1M -mmin +1 -delete
git hash-object "$D/zeros3.go">"$P/engine.txt"
(cd "$D";go test -c -o "$B" *.go)>"$P/build.txt" 2>&1;r=$?;echo "$r">"$P/build.exit";test "$r" = 0 || exit "$r"
for mode in small wide;do small="";test "$mode" != small || small=1;(cd "$D";TMPDIR="$W/fixture-tmp-1018" GOGC=90 ZEROS3_1018_SMALL="$small" "$B" -test.run '^TestBacklogMerkleRank1018$' -test.v -test.timeout=20m)>"$P/$mode.txt" 2>&1;r=$?;echo "$r">"$P/$mode.exit";test "$r" = 0 || break;done
rm -f "$B";exit "$r"
