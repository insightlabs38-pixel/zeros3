#!/bin/bash
W="$1";export PATH="$2:$PATH" GOTOOLCHAIN=local GOPROXY=off GOMAXPROCS=2 GOGC=35 GOCACHE=/tmp/zs135-gocache
P="$W/packrank676v2-native";S=/tmp/zs-packrank676-stock;D=/tmp/zs-packrank676v2-native;SB=/tmp/zs-packrank676-stock.test;B=/tmp/zs-packrank676v2.test
export ZEROS3_BACKLOG_676_SHARED=/tmp/zs-packrank676-shared
echo "unit=676v2 start=$(date -u +%FT%TZ)"
(cd "$D";GOGC=90 ZEROS3_PRODUCER_UPDATE=1 "$SB" -test.run '^TestDF45ProducerIdentity$' -test.v -test.timeout=10m)> "$P/identity-update.txt" 2>&1;r=$?;echo "$r">"$P/identity-update.exit"
if [ "$r" = 0 ];then
 git hash-object "$D/zeros3.go" > "$P/engine-git.txt";sha256sum "$D/zeros3.go" > "$P/engine-sha256.txt"
 diff -u --label a/zeros3.go --label b/zeros3.go "$S/zeros3.go" "$D/zeros3.go" > "$P/native.patch";test "$?" -lt 2||exit 1
 replay=$(mktemp -d /tmp/zs676v2-replay-XXXX);cp "$S/zeros3.go" "$replay/zeros3.go"
 (cd "$replay";patch --fuzz=0 -p1 < "$P/native.patch" && cmp zeros3.go "$D/zeros3.go" && git hash-object zeros3.go && sha256sum zeros3.go)> "$P/exact-replay.txt" 2>&1;r=$?;echo "$r">"$P/exact-replay.exit";rm -f "$replay/zeros3.go";rmdir "$replay"
fi
if [ "$r" = 0 ];then (cd "$S";go test -c -o "$SB" *.go)> "$P/stock-build.txt" 2>&1;r=$?;echo "$r">"$P/stock-build.exit";fi
if [ "$r" = 0 ];then (cd "$S";GOGC=90 ZEROS3_BACKLOG_676_MODE=init "$SB" -test.run '^TestBacklogPackRankSameStore676$' -test.v -test.timeout=20m)> "$P/shared-init.txt" 2>&1;r=$?;echo "$r">"$P/shared-init.exit";fi
if [ "$r" = 0 ];then (cd "$S";GOGC=90 ZEROS3_BACKLOG_676_MODE=analyze ZEROS3_BACKLOG_676_PLAN_OUT="$P/stock-plan.json" "$SB" -test.run '^TestBacklogPackRankSameStore676$' -test.v -test.timeout=20m)> "$P/stock-panel.txt" 2>&1;r=$?;echo "$r">"$P/stock-panel.exit";fi
if [ "$r" = 0 ];then (cd "$D";go test -c -o "$B" *.go)> "$P/build.txt" 2>&1;r=$?;echo "$r">"$P/build.exit";fi
if [ "$r" = 0 ];then (cd "$D";GOGC=90 ZEROS3_BACKLOG_676_MODE=analyze ZEROS3_BACKLOG_676_PLAN_OUT="$P/candidate-plan.json" "$B" -test.run '^Test(BacklogPackRankSameStore676|BacklogPackRankExact676|BacklogPackRankTiming676|DF45ProducerIdentity)$' -test.v -test.timeout=30m)> "$P/panel.txt" 2>&1;r=$?;echo "$r">"$P/panel.exit";fi
if [ "$r" = 0 ];then cmp "$P/stock-plan.json" "$P/candidate-plan.json" > "$P/same-plan-cmp.txt" 2>&1;r=$?;echo "$r">"$P/same-plan-cmp.exit";fi
if [ "$r" = 0 ];then (cd "$D";GOGC=90 "$B" -test.run '^TestBacklogNativePackRank676$' -test.v -test.timeout=20m)> "$P/native-apply-panel.txt" 2>&1;r=$?;echo "$r">"$P/native-apply-panel.exit";fi
echo "unit=676v2 normal terminal=$(date -u +%FT%TZ) r=$r";exit "$r"
