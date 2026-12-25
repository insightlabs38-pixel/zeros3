#!/bin/bash
W="$1";export PATH="$2:$PATH" GOTOOLCHAIN=local GOPROXY=off GOMAXPROCS=2 GOGC=35 GOCACHE=/tmp/zs135-gocache ZEROS3_BACKLOG_675_INDEX="$W/promtcs674-study/thanos-v2/index"
P="$W/tsdb675-study";D=/tmp/zs-tsdb675-src;B=/tmp/zs-tsdb675.test
echo "unit=675 start=$(date -u +%FT%TZ)"
(cd "$D";go test -c -o "$B" *.go)> "$P/build.txt" 2>&1;r=$?;echo "$r">"$P/build.exit"
if [ "$r" = 0 ];then (cd "$D";GOGC=90 "$B" -test.run '^TestBacklogNativeTSDBGeometry675$' -test.v -test.timeout=20m)> "$P/panel.txt" 2>&1;r=$?;echo "$r">"$P/panel.exit";fi
echo "unit=675 terminal=$(date -u +%FT%TZ) r=$r";exit "$r"
