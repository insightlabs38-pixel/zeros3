#!/bin/bash
set -u
W="$1";G="$2";Q="$W/clrowners1182-native";D="$W/fixture-tmp-1182/src";P="$W/fixture-tmp-1182"
export GOTMPDIR="$P/gotmp" PATH="$G:$PATH" GOTOOLCHAIN=local GOPROXY=off GOMAXPROCS=2 GOGC=35 GOCACHE=/tmp/zs135-gocache ZEROS3_BACKLOG_1182_ROOT="$W/clr112-corpus"
cp "$D/zeros3.go" "$P/candidate.go.tmp";cp "$Q/paired-whole-test.go.txt" "$D/zeros3_backlog_clrowners1182_test.go"
mkdir -p /tmp/zs-runtime1182
for arm in candidate stock;do
 if [ "$arm" = stock ];then cp /tmp/zs-base179/zeros3.go "$D/zeros3.go";fi
 find /tmp/zs135-gocache -type f -name '*-d' -size +1M -mmin +1 -delete
 (cd "$D";go test -c -o "$P/$arm-bin" *.go)> "$Q/paired-$arm-build.txt" 2>&1;r=$?;echo "$r">"$Q/paired-$arm-build.exit";if [ "$r" != 0 ];then mv "$P/candidate.go.tmp" "$D/zeros3.go";exit "$r";fi
done
mv "$P/candidate.go.tmp" "$D/zeros3.go"
sha256sum "$P/candidate-bin" "$P/stock-bin" > "$Q/paired-binaries.sha256"
find /tmp/zs135-gocache -type f -name '*-d' -size +1M -delete
for rot in 0 1 2 3;do
 for f in "$W/clr112-corpus/"*.dll;do
  name=$(basename "$f");pattern=$(printf '%s' "$name"|sed 's/\./\\./g')
  if [ "$((rot%2))" = 0 ];then arms="stock candidate";else arms="candidate stock";fi
  for arm in $arms;do
   (cd "$D";GOTMPDIR=/tmp/zs-runtime1182 TMPDIR=/tmp/zs-runtime1182 GOGC=90 ZEROS3_BACKLOG_WHOLE_ONLY=1 "$P/$arm-bin" -test.run "^TestBacklogCLROwners1182$/^$pattern$" -test.v -test.timeout=5m)> "$Q/paired-$rot-$name-$arm.txt" 2>&1;r=$?;echo "$r">"$Q/paired-$rot-$name-$arm.exit";test "$r" = 0 || exit "$r"
  done
 done
done
rm -f "$P/candidate-bin" "$P/stock-bin"
