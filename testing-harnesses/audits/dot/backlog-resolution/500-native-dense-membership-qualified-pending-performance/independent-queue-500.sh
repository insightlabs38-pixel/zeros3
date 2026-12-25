#!/bin/bash
W="$1";export PATH="$2:$PATH" GOTOOLCHAIN=local GOPROXY=off GOMAXPROCS=2 GOGC=35 GOCACHE=/tmp/zs135-gocache
P="$W/partmemo500-candidate";D=/tmp/zs-partmemo500-native;B=/tmp/zs-partmemo500.test
deadline=$((SECONDS+7200))
while ! grep -q '^unit=499 terminal=' "$W/independent-queue-499.txt";do
 if [ "$SECONDS" -ge "$deadline" ];then echo "predecessor terminal receipt unavailable";exit 75;fi
 sleep 3
done
echo "unit=500 setup_start=$(date -u +%FT%TZ)"
(cd "$D";go test -c -o "$B" *.go) >"$P/setup-build.txt" 2>&1;r=$?;echo "$r">"$P/setup-build.exit"
if [ "$r" = 0 ];then
 (cd "$D";GOGC=90 ZEROS3_PRODUCER_UPDATE=1 "$B" -test.run '^TestDF45ProducerIdentity$' -test.v -test.timeout=8m) >"$P/identity-update.txt" 2>&1;r=$?;echo "$r">"$P/identity-update.exit"
 if [ "$r" = 0 ];then
  git hash-object "$D/zeros3.go" >"$P/engine-hash.txt"
  diff -u --label a/zeros3.go --label b/zeros3.go "$W/base151/zeros3.go" "$D/zeros3.go" >"$P/native.patch";test "$?" -lt 2||exit 1
  (cd "$W/base151";patch --dry-run --fuzz=0 -p1 < "$P/native.patch") >"$P/final-dry-replay.txt" 2>&1;r=$?;echo "$r">"$P/final-dry-replay.exit"
  if [ "$r" = 0 ];then
   (cd "$D";go test -c -o "$B" *.go) >"$P/build.txt" 2>&1;r=$?;echo "$r">"$P/build.exit"
   pattern='^(TestBacklogPartMemo500|TestDF45ProducerIdentity)$'
   if [ "$r" = 0 ];then (cd "$D";GOGC=90 ZEROS3_BACKLOG_251_ROOT="$W" "$B" -test.run "$pattern" -test.v -test.timeout=20m) >"$P/panel.txt" 2>&1;r=$?;echo "$r">"$P/panel.exit";fi
   if [ "$r" = 0 ];then
    (cd "$D";go test -race -c -o /tmp/zs-partmemo500-race.test *.go)> "$P/race-build.txt" 2>&1;r=$?;echo "$r">"$P/race-build.exit"
    if [ "$r" = 0 ];then (cd "$D";GOGC=90 ZEROS3_BACKLOG_251_ROOT="$W" /tmp/zs-partmemo500-race.test -test.run "$pattern" -test.v -test.timeout=25m) >"$P/race-panel.txt" 2>&1;r=$?;echo "$r">"$P/race-panel.exit";fi
   fi
  fi
 fi
fi
echo "unit=500 terminal=$(date -u +%FT%TZ) setup=$(cat "$P/setup-build.exit" 2>/dev/null) regen=$(cat "$P/identity-update.exit" 2>/dev/null) build=$(cat "$P/build.exit" 2>/dev/null) normal=$(cat "$P/panel.exit" 2>/dev/null) race=$(cat "$P/race-panel.exit" 2>/dev/null)"
