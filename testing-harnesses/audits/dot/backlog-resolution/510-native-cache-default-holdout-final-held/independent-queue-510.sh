#!/bin/bash
W="$1";export PATH="$2:$PATH" GOTOOLCHAIN=local GOPROXY=off GOMAXPROCS=2 GOGC=35 GOCACHE=/tmp/zs135-gocache
P="$W/protcache510-holdout";D=/tmp/zs-protcache510-src;B=/tmp/zs-protcache510.test
deadline=$((SECONDS+7200))
while ! grep -q '^unit=509 terminal=' "$W/independent-queue-509.txt";do
 if [ "$SECONDS" -ge "$deadline" ];then echo '509 terminal receipt unavailable';exit 75;fi
 sleep 4
done
S="$W/protcache507-candidate"
if [ "$(cat "$S/panel.exit" 2>/dev/null)" != 0 ] || [ "$(cat "$S/race-panel.exit" 2>/dev/null)" != 0 ] || [ "$(git hash-object "$D/zeros3.go")" != "$(cat "$S/engine-hash.txt")" ];then echo "unit=510 terminal=$(date -u +%FT%TZ) blocked=prior-native-qualification";exit 0;fi
echo "unit=510 build_start=$(date -u +%FT%TZ)"
(cd "$D";go test -c -o "$B" *.go)> "$P/build.txt" 2>&1;r=$?;echo "$r">"$P/build.exit"
if [ "$r" = 0 ];then (cd "$D";GOGC=90 ZEROS3_BACKLOG_251_ROOT="$W" "$B" -test.run '^TestBacklogProtCache510$' -test.v -test.timeout=25m)> "$P/panel.txt" 2>&1;r=$?;echo "$r">"$P/panel.exit";fi
echo "unit=510 terminal=$(date -u +%FT%TZ) build=$(cat "$P/build.exit") panel=$(cat "$P/panel.exit" 2>/dev/null)"
