#!/bin/bash
W="$1"; export PATH="$2:$PATH" GOTOOLCHAIN=local GOPROXY=off GOMAXPROCS=2 GOGC=35 GOCACHE=/tmp/zs135-gocache
deadline=$((SECONDS+7200))
while ! grep -q '^unit=468 terminal=' "$W/independent-queue-468.txt"; do
 if [ "$SECONDS" -ge "$deadline" ];then echo "predecessor terminal receipt unavailable";exit 75;fi
 sleep 3
done
P="$W/cdcgate470-candidate";D=/tmp/zs-cdcgate470-src;B=/tmp/zs-cdcgate470.test
echo "unit=470 build_start=$(date -u +%FT%TZ)"
(cd "$D"; go test -c -o "$B" *.go) >"$P/setup-build.txt" 2>&1; r=$?;echo "$r">"$P/setup-build.exit"
if [ "$r" = 0 ];then
 (cd "$D"; GOGC=90 ZEROS3_PRODUCER_UPDATE=1 "$B" -test.run '^TestDF45ProducerIdentity$' -test.v -test.timeout=8m) >"$P/identity-update.txt" 2>&1;r=$?;echo "$r">"$P/identity-update.exit"
 if [ "$r" = 0 ];then
  git hash-object "$D/zeros3.go" >"$P/engine-hash.txt"
  diff -u --label a/zeros3.go --label b/zeros3.go "$W/base151/zeros3.go" "$D/zeros3.go" >"$P/native.patch"; test "$?" -lt 2 || exit 1
  (cd "$D"; go test -c -o "$B" *.go) >"$P/build.txt" 2>&1;r=$?;echo "$r">"$P/build.exit"
  if [ "$r" = 0 ];then
   (cd "$D"; GOGC=90 ZEROS3_BACKLOG_251_ROOT="$W" "$B" -test.run '^(TestBacklogCDCWord470|TestDF58ExactBoundaries|TestDF58ResumeState|TestDF58ReaderEdges|TestDF58IngestPaths|TestDF45ProducerIdentity)' -test.v -test.timeout=15m) >"$P/panel.txt" 2>&1;r=$?;echo "$r">"$P/panel.exit"
   if [ "$r" = 0 ]; then
    (cd "$D"; go test -race -c -o /tmp/zs-cdcgate470-race.test *.go) >"$P/race-build.txt" 2>&1;r=$?;echo "$r">"$P/race-build.exit"
    if [ "$r" = 0 ];then
     agg=0
     for spec in 'exact-holdout:^(TestBacklogCDCWord470Exact|TestBacklogCDCWord470NativeChunkerHoldout)' 'owner:^(TestDF58ExactBoundaries|TestDF58ResumeState|TestDF58ReaderEdges|TestDF58IngestPaths|TestDF45ProducerIdentity)';do
      name="${spec%%:*}";pat="${spec#*:}";(cd "$D";GOGC=90 ZEROS3_BACKLOG_251_ROOT="$W" /tmp/zs-cdcgate470-race.test -test.run "$pat" -test.v -test.timeout=15m) >"$P/race-$name.txt" 2>&1;q=$?;echo "$q">"$P/race-$name.exit";if [ "$q" != 0 ];then agg=$q;fi
     done
     echo "$agg">"$P/race-panel.exit"
    fi
   fi
  fi
 fi
fi
echo "unit=470 terminal=$(date -u +%FT%TZ) setup=$(cat "$P/setup-build.exit") regen=$(cat "$P/identity-update.exit" 2>/dev/null) build=$(cat "$P/build.exit" 2>/dev/null) normal=$(cat "$P/panel.exit" 2>/dev/null) race=$(cat "$P/race-panel.exit" 2>/dev/null)"
