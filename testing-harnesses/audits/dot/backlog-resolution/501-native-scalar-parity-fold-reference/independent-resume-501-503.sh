#!/bin/bash
set -u
W="$1"; export PATH="$2:$PATH" GOTOOLCHAIN=local GOPROXY=off GOMAXPROCS=2 GOGC=35 GOCACHE=/tmp/zs135-gocache
deadline=$((SECONDS+2400))
while ! grep -q '^unit=500 recovery_terminal=' "$W/independent-resume-500-503.txt";do
 if [ "$SECONDS" -ge "$deadline" ]; then echo '500 recovery receipt unavailable';exit 75;fi
 sleep 5
done
for n in 501 502 503; do
 case $n in 501) P="$W/scalarfold501-study";D=/tmp/zs-scalarfold501-src;B=/tmp/zs-scalarfold501.test;pat=TestBacklogScalarFold501;; 502) P="$W/gftable502-study";D=/tmp/zs-gftable502-src;B=/tmp/zs-gftable502.test;pat=TestBacklogGFTable502;; 503) P="$W/partmemo503-holdout";D=/tmp/zs-partmemo503-src;B=/tmp/zs-partmemo503.test;pat=TestBacklogPartMemo503;
 if [ "$(cat "$W/partmemo500-candidate/race-resumed.exit")" != 0 ] || ! grep -q '^--- PASS: TestBacklogPartMemo500' "$W/partmemo500-candidate/race-resumed.txt";then echo "unit=503 recovery_terminal=$(date -u +%FT%TZ) blocked=prior-native-qualification";exit 0;fi;; esac
 if [ -s "$W/independent-queue-$n.txt" ]; then echo "Original queue $n advanced; stop recovery chain to avoid duplicates";exit 75;fi
 echo "unit=$n recovery_build_start=$(date -u +%FT%TZ)"
 (cd "$D";go test -c -o "$B" *.go) >"$P/build.txt" 2>&1;r=$?;echo "$r">"$P/build.exit"
 if [ "$r" = 0 ];then (cd "$D";GOGC=90 ZEROS3_BACKLOG_251_ROOT="$W" "$B" -test.run "^$pat$" -test.v -test.timeout=25m)> "$P/panel.txt" 2>&1;r=$?;echo "$r">"$P/panel.exit";fi
 echo "unit=$n recovery_terminal=$(date -u +%FT%TZ) build=$(cat "$P/build.exit") panel=$(cat "$P/panel.exit" 2>/dev/null)"
done
