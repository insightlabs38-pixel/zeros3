#!/bin/bash
W="$1"; G="$2"; P="$W/listdisk993-native";D=/tmp/zs-listdisk993-src;B="$W/fixture-tmp-993/worker.test"
export PATH="$G:$PATH" GOTOOLCHAIN=local GOPROXY=off GOMAXPROCS=2 GOGC=35 GOCACHE=/tmp/zs135-gocache ZEROS3_BACKLOG_993_ROOT="$W"
find /tmp/zs135-gocache -type f -name '*-d' -size +1M -mmin +1 -delete
(cd "$D";go test -c -o "$B" *.go)> "$P/build-holdout.txt" 2>&1;r=$?;echo "$r">"$P/build-holdout.exit";test "$r" = 0 || exit "$r"
for n in 1 2;do
 (cd "$D";TMPDIR="$W/fixture-tmp-993" GOGC=90 ZEROS3_993_WORKERS="$n" ZEROS3_993_WIDE_ONLY=1 "$B" -test.run '^TestBacklogListDisk993$' -test.v -test.timeout=20m)>"$P/panel-$n.txt" 2>&1;r=$?;echo "$r">"$P/panel-$n.exit";test "$r" = 0 || exit "$r"
done
rm -f "$B"
