#!/usr/bin/env bash
set -euo pipefail
repo=$1;parent=$2;stage=$3;at=$4;upstream=$5
for f in selected-suite selected-race selected-vet assembly-astock assembly-asm assembly-parallel oracle-oracle-stock oracle-oracle-both cycles-text-wide cycles-ladder-wide cycles-group-true;do
 grep -q '^PASS$' "raw/$f.txt"
done
test "$(wc -l <raw/standalone.sha256)" = 2
cmp raw/selected-EDMONDS.receipt raw/edmonds-stock.receipt
for x in ORACLE NATIVE ASSEMBLE TIE;do cmp "tmp/native-$x.expected" "raw/selected-$x.receipt";done
python3 code/summarize.py edmonds >raw/edmonds-pairs.tsv
python3 code/summarize.py oracle >raw/oracle-pairs.tsv
python3 code/summarize.py assembly >raw/assembly-pairs.tsv
python3 code/native_summary.py >raw/native-perf-pairs.tsv
python3 code/report.py
out="$stage/MA61";mkdir -p "$out"/{raw,code,patches}
cp README.md PLAN.md METHOD.md REPRODUCE.md NEXT.md "$out/"
cp code/*.{py,sh,go} "$out/code/"
cp patches/*.patch "$out/patches/"
cp raw/{source.sha256,scope.sha256,refs-claim.txt,refs-close.txt,selected-source.sha256,standalone.sha256,selection.txt,*-pairs.tsv,edmonds-stock.receipt,edmonds-combined.receipt,oracle-oracle-stock.receipt,oracle-oracle-both.receipt,selected-*.receipt,oracle-first-mutation.diff,admissions.tsv,environment.txt} "$out/raw/"
normalize(){ sed -E "s|$PWD/tmp|<scratch>|g;s|$PWD|<unit>|g"; }
for f in raw/{edmonds-stock.txt,edmonds-combined.txt,oracle-oracle-stock.txt,oracle-oracle-both.txt,assembly-astock.txt,assembly-parallel.txt,cycles-*.txt,selected-{suite,race,vet}.txt}; do
 normalize <"$f" >"$out/raw/$(basename "$f")"
done
for k in bench obench abench nperf;do
 for f in raw/"$k"-*-[1234].txt;do
   if [ -f "$f" ];then printf '\n=== %s ===\n' "$(basename "$f")";normalize <"$f";fi
 done >"$out/raw/$k-timing.log"
done
python3 code/ledgers.py "$stage" "$repo" "$parent"
printf '# ZeroS3 Dot research state\n\n- MA61 closed EFFECTIVE, %s. Exact contraction/expansion scratch reuse plus local oracle choices. Native components on this panel were shallow, and typed assembly/duplicate options remain independent controls unless selected in the proof.\n- Reviewed DF39 a87a40f288f58495b4ec8049522ff31cd2fb4d43 lines 92,695–93,017. Latest observed upstream %s.\n- Next: LR39 guarded shared-component moves under a real work budget. Next contiguous implementation coverage is MA62 at DF39 line 93,018 or equivalent in the newest explicitly closed source. No active lease claimed.\n' "$at" "$upstream" >"$stage/STATE.md"
