#!/bin/bash
W="$1";G="$2";P="$W/nsresident983-study";D=/tmp/zs-nsresident983-src;B=/tmp/zs-nsresident983.test
export ZEROS3_BACKLOG_983_ROOT="$W" PATH="$G:$PATH" GOTOOLCHAIN=local GOPROXY=off GOMAXPROCS=2 GOGC=35 GOCACHE=/tmp/zs135-gocache
find /tmp/zs135-gocache -type f -size +1M -name '*-d' -mmin +1 -delete
(cd "$D";go test -c -o "$B" *.go)> "$P/build.txt" 2>&1;r=$?;echo "$r">"$P/build.exit"
if [ "$r" = 0 ];then
 for geom in repeated unique mixed;do
  if [ "$geom" = unique ];then val=1;else val=;fi
  if [ "$geom" = mixed ];then mix=1;else mix=;fi
  (cd "$D";GOGC=90 ZEROS3_983_UNIQUE="$val" ZEROS3_983_MIXED="$mix" "$B" -test.run '^TestBacklogNSResident983$' -test.v -test.timeout=10m)> "$P/$geom.txt" 2>&1;r=$?;echo "$r">"$P/$geom.exit";if [ "$r" != 0 ];then break;fi
 done
fi
rm -f "$B";exit "$r"
