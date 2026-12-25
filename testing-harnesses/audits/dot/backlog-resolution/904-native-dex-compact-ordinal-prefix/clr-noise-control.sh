#!/bin/bash
W="$1"; P="$W/prefix904-native";OLD=/tmp/zs-prefix904-aa-stock.test;NEW=/tmp/zs-prefix904-aa-native.test
export GOMAXPROCS=2 GOGC=90 ZEROS3_BACKLOG_897_ROOT="$W" TMPDIR="$W/fixture-tmp-904"
sha256sum "$OLD" "$NEW">"$P/clr-noise-binaries.txt"
r=0
for pair in 0 1 2 3 4;do
 for arm in 0 1;do
  "$OLD" -test.run '^TestBacklogPrefixCorpus897$/(newtonsoft|system.text)' -test.v -test.timeout=10m >"$P/clr-aa-$pair-$arm.txt" 2>&1;r=$?;echo "$r">"$P/clr-aa-$pair-$arm.exit";[ "$r" = 0 ]||break 2
 done
done
if [ "$r" = 0 ];then
 for pair in 0 1 2;do
  if [ "$((pair%2))" = 0 ];then arms="stock native";else arms="native stock";fi
  for arm in $arms;do
   if [ "$arm" = stock ];then exe="$OLD";else exe="$NEW";fi
   "$exe" -test.run '^TestBacklogPrefixCorpus897$/(newtonsoft|system.text)' -test.v -test.timeout=10m >"$P/clr-ab-$pair-$arm.txt" 2>&1;r=$?;echo "$r">"$P/clr-ab-$pair-$arm.exit";[ "$r" = 0 ]||break 2
  done
 done
fi
rm -f "$OLD" "$NEW";echo "$r">"$P/clr-noise.exit";exit "$r"
