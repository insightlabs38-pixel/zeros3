#!/bin/bash
W="$1";export PATH="$2:$PATH" GOTOOLCHAIN=local GOPROXY=off GOMAXPROCS=2 GOGC=35 GOCACHE=/tmp/zs135-gocache
P="$W/archivetrace622-study";D=/tmp/zs-archivetrace622-src;B=/tmp/zs-archivetrace622.test
echo "unit=622 build_start=$(date -u +%FT%TZ)"
python "$P/trace.py" >"$P/trace.txt" 2>&1;r=$?;echo "$r">"$P/trace.exit";test "$r" = 0||exit "$r"
(cd "$D";go test -c -o "$B" *.go)> "$P/build.txt" 2>&1;r=$?;echo "$r">"$P/build.exit"
if [ "$r" = 0 ];then (cd "$D";GOGC=90 ZEROS3_BACKLOG_622_TS=/tmp/zs-ts528-corpus ZEROS3_BACKLOG_622_TRACES="$P" "$B" -test.run '^TestBacklogArchiveTrace622$' -test.v -test.timeout=25m)> "$P/panel.txt" 2>&1;r=$?;echo "$r">"$P/panel.exit";fi
echo "unit=622 terminal=$(date -u +%FT%TZ) build=$(cat "$P/build.exit") panel=$(cat "$P/panel.exit" 2>/dev/null)"
