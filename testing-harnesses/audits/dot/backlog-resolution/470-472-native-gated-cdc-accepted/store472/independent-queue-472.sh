#!/bin/bash
W="$1";export PATH="$2:$PATH" GOTOOLCHAIN=local GOPROXY=off GOMAXPROCS=2 GOGC=35 GOCACHE=/tmp/zs135-gocache
deadline=$((SECONDS+7200))
while ! grep -q '^unit=471 terminal=' "$W/independent-queue-471.txt";do
 if [ "$SECONDS" -ge "$deadline" ];then echo "predecessor terminal receipt unavailable";exit 75;fi
 sleep 3
done
if [ "$(cat "$W/cdcgate470-candidate/panel.exit" 2>/dev/null)" != 0 ] || [ "$(cat "$W/cdcgate470-candidate/race-panel.exit" 2>/dev/null)" != 0 ]; then echo "unit=472 terminal=$(date -u +%FT%TZ) held=470-not-qualified";exit 0;fi
P="$W/cdcgate472-study";D=/tmp/zs-cdcgate472-src;B=/tmp/zs-cdcgate472.test;mkdir -p "$D"
cp /tmp/zs-cdcgate470-src/zeros3.go "$D/zeros3.go";cp "$W/cdcgate470-candidate/zeros3_backlog_cdcword470_test.go" "$D/";cp "$P/"*.go "$D/"
echo "unit=472 build_start=$(date -u +%FT%TZ)"
git hash-object "$D/zeros3.go" >"$P/engine-hash.txt"
test "$(cat "$P/engine-hash.txt")" = "$(cat "$W/cdcgate470-candidate/engine-hash.txt")" || { echo "unit=472 terminal=$(date -u +%FT%TZ) held=engine-mismatch";exit 1;}
(cd "$D";go test -c -o "$B" *.go) >"$P/build.txt" 2>&1;r=$?;echo "$r">"$P/build.exit"
if [ "$r" = 0 ];then (cd "$D";GOGC=90 ZEROS3_BACKLOG_251_ROOT="$W" "$B" -test.run '^TestBacklogCDCStore472$' -test.v -test.timeout=10m) >"$P/panel.txt" 2>&1;r=$?;echo "$r">"$P/panel.exit";fi
echo "unit=472 terminal=$(date -u +%FT%TZ) build=$(cat "$P/build.exit") panel=$(cat "$P/panel.exit" 2>/dev/null)"
