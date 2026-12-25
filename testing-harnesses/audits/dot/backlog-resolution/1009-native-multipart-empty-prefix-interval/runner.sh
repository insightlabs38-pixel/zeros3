#!/bin/bash
W="$1";G="$2";P="$W/mpprefix1009-native";D=/tmp/zs-mpprefix1009-src;B="$W/fixture-tmp-1009/run.test"
export PATH="$G:$PATH" GOTOOLCHAIN=local GOPROXY=off GOMAXPROCS=2 GOGC=35 GOCACHE=/tmp/zs135-gocache
find /tmp/zs135-gocache -type f -name '*-d' -size +1M -mmin +1 -delete
(cd "$D";go test -c -o "$B" *.go)>"$P/build.txt" 2>&1;r=$?;echo "$r">"$P/build.exit";test "$r" = 0 || exit "$r"
for mode in small wide;do S="";test "$mode" != small || S=1;(cd "$D";TMPDIR="$W/fixture-tmp-1009" GOGC=90 ZEROS3_1009_SMALL="$S" "$B" -test.run '^TestBacklogMPPrefix1009(Proof)?$' -test.v -test.timeout=30m)>"$P/$mode.txt" 2>&1;r=$?;echo "$r">"$P/$mode.exit";test "$r" = 0 || break;done
rm -f "$B";exit "$r"
