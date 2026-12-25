#!/bin/bash
W="$1"; export PATH="$2:$PATH" GOTOOLCHAIN=local GOPROXY=off GOMAXPROCS=2 GOGC=35 GOCACHE=/tmp/zs135-gocache
deadline=$((SECONDS+7200))
while ! grep -q '^unit=453 terminal=' "$W/independent-queue-453.txt"; do if [ "$SECONDS" -ge "$deadline" ]; then echo "predecessor terminal receipt unavailable"; exit 75; fi; sleep 3; done
P="$W/prognarrow446-candidate"; D=/tmp/zs-prognarrow446-native
run='^(TestBacklogProgNarrow446|TestDF53|TestDF45ProducerIdentity)'
echo "unit=446 normal_start=$(date -u +%FT%TZ)"
(cd "$D"; go test -c -o /tmp/zs-prognarrow446.test *.go) >"$P/build.txt" 2>&1; r=$?; echo "$r">"$P/build.exit"
if [ "$r" = 0 ]; then
 (cd "$D"; GOGC=90 ZEROS3_BACKLOG_251_ROOT="$W" /tmp/zs-prognarrow446.test -test.run "$run" -test.v -test.timeout=12m) >"$P/panel.txt" 2>&1; r=$?; echo "$r">"$P/panel.exit"
 if [ "$r" = 0 ]; then
  (cd "$D"; GOGC=35 go test -race -c -o /tmp/zs-prognarrow446-race.test *.go) >"$P/race-build.txt" 2>&1; r=$?; echo "$r">"$P/race-build.exit"
  if [ "$r" = 0 ]; then
   # One race build; split slow actual families before timing out and
   # preserve every separate receipt. Same tests and assertions.
   agg=0
   for family in Go ELF DEX;do
    (cd "$D"; GOGC=90 ZEROS3_BACKLOG_251_ROOT="$W" /tmp/zs-prognarrow446-race.test -test.run "^TestBacklogProgNarrow446Native$/^$family$" -test.v -test.timeout=15m) >"$P/race-$family.txt" 2>&1
    q=$?;echo "$q">"$P/race-$family.exit";if [ "$q" != 0 ];then agg=$q;fi
   done
   (cd "$D"; GOGC=90 ZEROS3_BACKLOG_251_ROOT="$W" /tmp/zs-prognarrow446-race.test -test.run '^(TestBacklogProgNarrow446Geometry|TestDF53|TestDF45ProducerIdentity)' -test.v -test.timeout=15m) >"$P/race-owner.txt" 2>&1
   q=$?;echo "$q">"$P/race-owner.exit";if [ "$q" != 0 ];then agg=$q;fi
   cat "$P/race-Go.txt" "$P/race-ELF.txt" "$P/race-DEX.txt" "$P/race-owner.txt" >"$P/race-panel.txt";echo "$agg">"$P/race-panel.exit"
  fi
 fi
fi
echo "unit=446 terminal=$(date -u +%FT%TZ) build=$(cat "$P/build.exit") normal=$(cat "$P/panel.exit" 2>/dev/null) race=$(cat "$P/race-panel.exit" 2>/dev/null)"
