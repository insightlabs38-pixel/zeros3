#!/bin/bash
set -u
W="$1";export PATH="$2:$PATH" GOTOOLCHAIN=local GOPROXY=off GOMAXPROCS=2 GOGC=35 GOCACHE=/tmp/zs135-gocache
P="$W/shortlist561-candidate";S=/tmp/zs-shortlist561-stock;D=/tmp/zs-shortlist561-native
base="/tmp/zs-shortlist561-fixed-base-$(date -u +%H%M%S)"
stock="$base-stock";candidate="$base-candidate"
echo "unit=561 fixed-fixture start=$(date -u +%FT%TZ) base=$base"
for arm in stock candidate;do
 if [ "$arm" = stock ];then dd="$S";else dd="$D";fi
 cp "$P/zeros3_backlog_shortlist561_fixed_fixture_test.go" "$dd/"
 (cd "$dd";go test -c -o "/tmp/zs-shortlist561-fixed-$arm.test" *.go)> "$P/fixed-$arm-build.txt" 2>&1;r=$?;echo "$r">"$P/fixed-$arm-build.exit";[ "$r" = 0 ]||exit "$r"
done
(cd "$S";GOGC=90 ZEROS3_BACKLOG_251_ROOT="$W" ZEROS3_BACKLOG_FIXED_ROOT="$base" /tmp/zs-shortlist561-fixed-stock.test -test.run '^TestBacklogShortlist561Fixture$' -test.v -test.timeout=15m)> "$P/fixed-fixture-build.txt" 2>&1;r=$?;echo "$r">"$P/fixed-fixture-build.exit";[ "$r" = 0 ]||exit "$r"
du -sh "$base" > "$P/fixed-fixture-size.txt";df -h /tmp >> "$P/fixed-fixture-size.txt"
cp -a "$base" "$stock" && cp -a "$base" "$candidate" || exit 1
for arm in stock candidate;do
 if [ "$arm" = stock ];then dd="$S";fixture="$stock";else dd="$D";fixture="$candidate";fi
 (cd "$dd";GOGC=90 ZEROS3_BACKLOG_FIXED_ROOT="$fixture" "/tmp/zs-shortlist561-fixed-$arm.test" -test.run '^TestBacklogShortlist561FixedPlan$' -test.v -test.timeout=20m)> "$P/fixed-$arm-panel.txt" 2>&1;r=$?;echo "$r">"$P/fixed-$arm-panel.exit";[ "$r" = 0 ]||exit "$r"
 grep 'FIXED_GOLDEN' "$P/fixed-$arm-panel.txt" |sed -E 's/.*FIXED_GOLDEN/FIXED_GOLDEN/;s/ evals=.*//'|sort > "$P/fixed-$arm.golden"
done
diff -u "$P/fixed-stock.golden" "$P/fixed-candidate.golden" > "$P/fixed-golden-diff.txt";r=$?;echo "$r">"$P/fixed-golden.exit";[ "$r" = 0 ]||exit "$r"
(cd "$D";GOGC=90 ZEROS3_BACKLOG_251_ROOT="$W" ZEROS3_BACKLOG_PACKSMALL=1 /tmp/zs-shortlist561-fixed-candidate.test -test.run '^TestBacklogShortlist561Small$' -test.v -test.timeout=15m)> "$P/fixed-packsmall-panel.txt" 2>&1;r=$?;echo "$r">"$P/fixed-packsmall-panel.exit";[ "$r" = 0 ]||exit "$r"
(cd "$D";go test -race -c -o /tmp/zs-shortlist561-fixed-race.test *.go)> "$P/fixed-race-build.txt" 2>&1;r=$?;echo "$r">"$P/fixed-race-build.exit";[ "$r" = 0 ]||exit "$r"
(cd "$D";GOGC=90 ZEROS3_BACKLOG_251_ROOT="$W" /tmp/zs-shortlist561-fixed-race.test -test.run '^(TestBacklogShortlist561Exact|TestBacklogShortlist561Small|TestDF45ProducerIdentity)$' -test.v -test.timeout=25m)> "$P/fixed-race-panel.txt" 2>&1;r=$?;echo "$r">"$P/fixed-race-panel.exit";[ "$r" = 0 ]||exit "$r"
echo "unit=561 fixed-fixture terminal=$(date -u +%FT%TZ) exact=0 packsmall=0 race=0"
