#!/bin/bash
W="$1"; export PATH="$2:$PATH" GOTOOLCHAIN=local GOPROXY=off GOMAXPROCS=2 GOGC=35 GOCACHE=/tmp/zs135-gocache
deadline=$((SECONDS+7200))
while ! grep -q '^unit=446 terminal=' "$W/independent-queue-446-retry.txt"; do if [ "$SECONDS" -ge "$deadline" ]; then echo "predecessor terminal receipt unavailable"; exit 75; fi; sleep 3; done
P="$W/copynarrow448-candidate"; D=/tmp/zs-copynarrow448-native
run='^(TestBacklogCopyNarrow448|TestDF95|TestDF24PlanCacheExact|TestDF24PlanCacheApplyEquivalent|TestDF24PlanCacheIncremental|TestDF24PlanCacheRestart|TestDF45ProducerIdentity)'
echo "unit=448 normal_start=$(date -u +%FT%TZ)"
(cd "$D"; go test -c -o /tmp/zs-copynarrow448.test *.go) >"$P/build.txt" 2>&1; r=$?; echo "$r">"$P/build.exit"
if [ "$r" = 0 ]; then
 (cd "$D"; GOGC=90 ZEROS3_BACKLOG_251_ROOT="$W" /tmp/zs-copynarrow448.test -test.run "$run" -test.v -test.timeout=12m) >"$P/panel.txt" 2>&1; r=$?; echo "$r">"$P/panel.exit"
 if [ "$r" = 0 ]; then
  (cd "$D"; GOGC=35 go test -race -c -o /tmp/zs-copynarrow448-race.test *.go) >"$P/race-build.txt" 2>&1; r=$?; echo "$r">"$P/race-build.exit"
  if [ "$r" = 0 ]; then
   (cd "$D"; GOGC=90 ZEROS3_BACKLOG_251_ROOT="$W" /tmp/zs-copynarrow448-race.test -test.run "$run" -test.v -test.timeout=10m) >"$P/race-panel.txt" 2>&1; echo $? >"$P/race-panel.exit"
  fi
 fi
fi
echo "unit=448 terminal=$(date -u +%FT%TZ) build=$(cat "$P/build.exit") normal=$(cat "$P/panel.exit" 2>/dev/null) race=$(cat "$P/race-panel.exit" 2>/dev/null)"
