#!/bin/bash
W="$1";G="$2";P="$W/prefix904-native";D=/tmp/zs-prefix904-native;S=/tmp/zs-prefix904-stock;BASE=/tmp/zs-base167/zeros3.go;B=/tmp/zs-prefix904-native.test;OLD=/tmp/zs-prefix904-stock.test;R=/tmp/zs-prefix904-race.test
export PATH="$G:$PATH" GOTOOLCHAIN=local GOPROXY=off GOMAXPROCS=2 GOGC=35 GOCACHE=/tmp/zs135-gocache ZEROS3_BACKLOG_897_ROOT="$W"
find /tmp/zs135-gocache -type f -size +20M -name '*-d' -mmin +5 -delete
(cd "$S";go test -c -o "$OLD" *.go)>"$P/stock-build.txt" 2>&1;r=$?;echo "$r">"$P/stock-build.exit"
if [ "$r" = 0 ];then (cd "$D";go test -c -o "$B" *.go)>"$P/setup-build.txt" 2>&1;r=$?;echo "$r">"$P/setup-build.exit";fi
if [ "$r" = 0 ];then (cd "$D";GOGC=90 ZEROS3_PRODUCER_UPDATE=1 "$B" -test.run '^TestDF45ProducerIdentity$' -test.v -test.timeout=10m)>"$P/identity-update.txt" 2>&1;r=$?;echo "$r">"$P/identity-update.exit";fi
if [ "$r" = 0 ];then
 git hash-object "$D/zeros3.go" >"$P/engine-git.txt";sha256sum "$D/zeros3.go" >"$P/engine-sha256.txt"
 diff -u --label a/zeros3.go --label b/zeros3.go "$BASE" "$D/zeros3.go">"$P/native.patch";test "$?" -lt 2||exit 1
 rp=$(mktemp -d /tmp/zs904-replay-XXXX);cp "$BASE" "$rp/zeros3.go"
 (cd "$rp";patch --fuzz=0 -p1 <"$P/native.patch" && cmp zeros3.go "$D/zeros3.go" && git hash-object zeros3.go && sha256sum zeros3.go)>"$P/exact-replay.txt" 2>&1;r=$?;echo "$r">"$P/exact-replay.exit";rm -f "$rp/zeros3.go";rmdir "$rp"
fi
if [ "$r" = 0 ];then (cd "$D";go test -c -o "$B" *.go)>"$P/build.txt" 2>&1;r=$?;echo "$r">"$P/build.exit";fi
if [ "$r" = 0 ];then (cd "$D";TMPDIR="$W/fixture-tmp-904" GOGC=90 "$B" -test.run '^Test(BacklogPrefixGeometry904|DF45ProducerIdentity)$' -test.v -test.timeout=20m)>"$P/geometry.txt" 2>&1;r=$?;echo "$r">"$P/geometry.exit";fi
if [ "$r" = 0 ];then
 for pair in 0 1; do
  if [ "$((pair%2))" = 0 ];then arms="stock native";else arms="native stock";fi
  for arm in $arms; do
   if [ "$arm" = stock ];then ex="$OLD";else ex="$B";fi
   TMPDIR="$W/fixture-tmp-904" GOGC=90 "$ex" -test.run '^TestBacklogPrefixCorpus897$' -test.v -test.timeout=20m >"$P/corpus-$pair-$arm.txt" 2>&1;r=$?;echo "$r">"$P/corpus-$pair-$arm.exit";[ "$r" = 0 ]||break 2
  done
  sed -n 's/^.*receipt897 /receipt897 /p' "$P/corpus-$pair-stock.txt" | sort >"$P/receipt-$pair-stock.txt"
  sed -n 's/^.*receipt897 /receipt897 /p' "$P/corpus-$pair-native.txt" | sort >"$P/receipt-$pair-native.txt"
  cmp "$P/receipt-$pair-stock.txt" "$P/receipt-$pair-native.txt";r=$?;echo "$r">"$P/receipt-$pair.exit";[ "$r" = 0 ]||break
 done
fi
if [ "$r" = 0 ];then (cd "$D";go test -race -c -o "$R" *.go)>"$P/race-build.txt" 2>&1;r=$?;echo "$r">"$P/race-build.exit";fi
if [ "$r" = 0 ];then (cd "$D";TMPDIR="$W/fixture-tmp-904" GOGC=55 ZEROS3_897_RACE_SMALL=1 "$R" -test.run '^TestBacklogPrefix(Corpus897|Geometry904)$' -test.v -test.timeout=20m)>"$P/race-panel.txt" 2>&1;r=$?;echo "$r">"$P/race-panel.exit";fi
rm -f "$OLD" "$B" "$R";exit "$r"
