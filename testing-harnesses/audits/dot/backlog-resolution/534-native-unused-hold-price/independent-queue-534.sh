#!/bin/bash
W="$1";export PATH="$2:$PATH" GOTOOLCHAIN=local GOPROXY=off GOMAXPROCS=2 GOGC=35 GOCACHE=/tmp/zs135-gocache
P="$W/unused534-study";D=/tmp/zs-unused534-src;B=/tmp/zs-unused534.test
echo "unit=534 build_start=$(date -u +%FT%TZ)"
(cd "$D";go test -c -o "$B" *.go)> "$P/build.txt" 2>&1;r=$?;echo "$r">"$P/build.exit"
if [ "$r" = 0 ];then
 for f in early later;do
  (cd "$D";GOGC=90 "$B" -test.run "^TestBacklogUnused534/$f$" -test.v -test.timeout=35m)> "$P/panel-$f.txt" 2>&1
  r=$?;echo "$r">"$P/panel-$f.exit"
  echo "unit=534 $f terminal=$(date -u +%FT%TZ) panel=$r"
 done
fi
echo "unit=534 terminal=$(date -u +%FT%TZ) build=$(cat "$P/build.exit") early=$(cat "$P/panel-early.exit" 2>/dev/null) later=$(cat "$P/panel-later.exit" 2>/dev/null)"
