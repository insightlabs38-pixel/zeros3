#!/usr/bin/env bash
set -euo pipefail
repo=$1;parent=$2;stage=$3;at=$4;upstream=$5
for p in selected-suite selected-race selected-vet rep-enum-check rep-wide-enum-check rep-race strict-quality;do
  grep -q '^PASS$' "raw/$p.txt"
done
test "$(grep -c 'modeled price suppressed valid native representation candidates' raw/rep-enum-stock.txt)" = 4
test "$(grep -c 'modeled price suppressed valid native representation candidates' raw/rep-wide-enum-stock.txt)" = 4
grep -q 'MA60MIGRATION_PRICE offered=0' raw/rep-wide-enum-check.txt
cmp raw/native-stock.receipt raw/native-patch.receipt
cmp tmp/native-stock.receipt.sorted raw/selected.receipt
test "$(wc -l <raw/standalone.sha256)" = 2
test "$(wc -l <raw/rep-standalone.sha256)" = 2
python3 code/report.py
out="$stage/MA60";mkdir -p "$out"/{raw,code,patches}
cp README.md PLAN.md METHOD.md REPRODUCE.md NEXT.md "$out/"
cp code/*.{py,sh,go} "$out/code/"
cp patches/*.patch "$out/patches/"
cp raw/{source.sha256,scope.sha256,refs-claim.txt,refs-close.txt,composed.sha256,standalone.sha256,rep-standalone.sha256,*-pairs.tsv,*-exact-*.receipt,selected.receipt,native-stock.receipt,native-patch.receipt,environment.txt,admissions.tsv} "$out/raw/"
normalize(){ sed -E "s|$PWD/tmp|<scratch>|g;s|$PWD|<unit>|g"; }
for p in raw/{partition-exact-stock.txt,partition-exact-combined.txt,surv-exact-surv-stock.txt,surv-exact-holder.txt,qual-native-stock.txt,qual-native-patch.txt,strict-quality.txt,native-prepare.txt,rep-*.txt,selected-{suite,race,vet}.txt};do
  normalize <"$p" >"$out/raw/$(basename "$p")"
done
for k in part surv key native;do
  for f in raw/"$k"-*-[1234].txt;do
    if [ -f "$f" ];then printf '\n=== %s ===\n' "$(basename "$f")";normalize <"$f";fi
  done >"$out/raw/$k-timing.log"
done
python3 code/ledgers.py "$stage" "$repo" "$parent"
printf '# ZeroS3 Dot research state\n\n- MA60 closed EFFECTIVE, %s. Selected exact flat partition, survivor prefix and holder-list key changes. Independent representation-enumeration fix verified with simulated high costs and true codec/structural fixtures. Keep default search work behavior until a deliberately scoped policy is chosen.\n- Reviewed DF39 a87a40f288f58495b4ec8049522ff31cd2fb4d43 lines 92,273–92,694. Latest observed upstream %s.\n- Next MA61: arborescence and oracle solver, starting at DF39 line 92,695 or equivalent on newest explicitly closed development source. See MA60/NEXT.md. No active lease claimed.\n' "$at" "$upstream" >"$stage/STATE.md"
