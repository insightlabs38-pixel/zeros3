#!/bin/bash
set -u
W="$1"; export PATH="$2:$PATH" GOTOOLCHAIN=local GOPROXY=off GOMAXPROCS=2 GOGC=35 GOCACHE=/tmp/zs135-gocache
P="$W/partmemo500-candidate"; D=/tmp/zs-partmemo500-native
# Previous executor disappeared while race panel was running. Preserve its logs.
if [ -f "$P/race-panel.exit" ] || grep -q '^unit=500 terminal=' "$W/independent-queue-500.txt"; then echo 'Original queue finished; do not duplicate'; exit 0; fi
if [ "$(stat -c %Y "$P/race-panel.txt")" -gt "$(( $(date +%s)-120 ))" ]; then echo 'Previous log recently advanced; unwilling to duplicate'; exit 75; fi
for n in setup-build identity-update final-dry-replay build panel race-build; do [ "$(cat "$P/$n.exit")" = 0 ] || exit 1; done
[ "$(git hash-object "$D/zeros3.go")" = "$(cat "$P/engine-hash.txt")" ] || exit 1
echo "unit=500 recovery_start=$(date -u +%FT%TZ)"
(cd "$D";GOGC=90 ZEROS3_BACKLOG_251_ROOT="$W" /tmp/zs-partmemo500-race.test -test.run '^(TestBacklogPartMemo500|TestDF45ProducerIdentity)$' -test.v -test.timeout=25m) > "$P/race-resumed.txt" 2>&1
r=$?;echo "$r">"$P/race-resumed.exit"
echo "unit=500 recovery_terminal=$(date -u +%FT%TZ) normal=$(cat "$P/panel.exit") race=$r"
for n in 501 502 503; do
 case $n in 501) P="$W/scalarfold501-study";D=/tmp/zs-scalarfold501-src;B=/tmp/zs-scalarfold501.test;pat=TestBacklogScalarFold501;; 502) P="$W/gftable502-study";D=/tmp/zs-gftable502-src;B=/tmp/zs-gftable502.test;pat=TestBacklogGFTable502;; 503) P="$W/partmemo503-holdout";D=/tmp/zs-partmemo503-src;B=/tmp/zs-partmemo503.test;pat=TestBacklogPartMemo503;;
 if [ "$(cat "$W/partmemo500-candidate/race-resumed.exit")" != 0 ] || ! grep -q '^--- PASS: TestBacklogPartMemo500' "$W/partmemo500-candidate/race-resumed.txt";then echo "unit=503 recovery_terminal=$(date -u +%FT%TZ) blocked=prior-native-qualification";exit 0;fi;; esac
 if [ -s "$W/independent-queue-$n.txt" ]; then echo "Original queue $n advanced; stop recovery chain to avoid duplicates";exit 75;fi
 echo "unit=$n recovery_build_start=$(date -u +%FT%TZ)"
 (cd "$D";go test -c -o "$B" *.go) >"$P/build.txt" 2>&1;r=$?;echo "$r">"$P/build.exit"
 if [ "$r" = 0 ];then (cd "$D";GOGC=90 ZEROS3_BACKLOG_251_ROOT="$W" "$B" -test.run "^$pat$" -test.v -test.timeout=25m)> "$P/panel.txt" 2>&1;r=$?;echo "$r">"$P/panel.exit";fi
 echo "unit=$n recovery_terminal=$(date -u +%FT%TZ) build=$(cat "$P/build.exit") panel=$(cat "$P/panel.exit" 2>/dev/null)"
done
