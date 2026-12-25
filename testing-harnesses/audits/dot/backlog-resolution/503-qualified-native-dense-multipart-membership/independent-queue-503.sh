#!/bin/bash
W="$1"; export PATH="$2:$PATH" GOTOOLCHAIN=local GOPROXY=off GOMAXPROCS=2 GOGC=35 GOCACHE=/tmp/zs135-gocache
P="$W/partmemo503-holdout";D=/tmp/zs-partmemo503-src;B=/tmp/zs-partmemo503.test
deadline=$((SECONDS+7200))
while ! grep -q '^unit=502 terminal=' "$W/independent-queue-502.txt";do
 if [ "$SECONDS" -ge "$deadline" ];then echo "predecessor terminal receipt unavailable";exit 75;fi
 sleep 3
done
if [ "$(cat "$W/partmemo500-candidate/race-panel.exit" 2>/dev/null)" != 0 ] || [ "$(cat "$W/partmemo500-candidate/panel.exit" 2>/dev/null)" != 0 ];then echo "unit=503 terminal=$(date -u +%FT%TZ) blocked=prior-native-qualification";exit 0;fi
echo "unit=503 build_start=$(date -u +%FT%TZ)"
(cd "$D";go test -c -o "$B" *.go) >"$P/build.txt" 2>&1;r=$?;echo "$r">"$P/build.exit"
if [ "$r" = 0 ];then (cd "$D";GOGC=90 ZEROS3_BACKLOG_251_ROOT="$W" "$B" -test.run '^TestBacklogPartMemo503$' -test.v -test.timeout=25m) >"$P/panel.txt" 2>&1;r=$?;echo "$r">"$P/panel.exit";fi
echo "unit=503 terminal=$(date -u +%FT%TZ) build=$(cat "$P/build.exit") panel=$(cat "$P/panel.exit" 2>/dev/null)"
