#!/bin/bash
W="$1";G="$2";P="$W/tsdbslice714-study";D=/tmp/zs-tsdbslice714-src;B=/tmp/zs-owner163-reference-714.test
export PATH="$G:$PATH" GOTOOLCHAIN=local GOPROXY=off GOMAXPROCS=2 GOGC=35 GOCACHE=/tmp/zs135-gocache
(cd "$D";go test -c -o "$B" *.go)> "$P/build.txt" 2>&1;r=$?;echo "$r">"$P/build.exit"
if [ "$r" = 0 ]; then
 for f in thanos-v2 promtool-v2;do
  (cd "$D";GOGC=90 env ZEROS3_BACKLOG_714_INDEX="$W/promtcs674-study/$f/index" ZEROS3_BACKLOG_714_TRACE="$P/$f.trace.json" "$B" -test.run '^TestBacklogNativeTSDBSlice714$' -test.v -test.timeout=20m)> "$P/$f-panel.txt" 2>&1;r=$?;echo "$r">"$P/$f-panel.exit";[ "$r" = 0 ] || break
 done
fi
echo "unit=714 terminal=$(date -u +%FT%TZ) r=$r";exit "$r"
