#!/bin/bash
set -euo pipefail
repo=${1:?repo};parent=${2:?parent};stage=${3:?stage};at=${4:?time};upstream=${5:?upstream}
for m in all history ordinal outside external blob rank top selected;do cmp raw/native-stock.receipt "raw/native-$m.receipt";done
grep -q '^PASS$' raw/index-qualify-all.txt
test -s raw/alias-pairs.tsv
test -s raw/blob-pairs.tsv
for q in selected composed blob;do
 grep -q '^PASS$' "raw/qualify-$q.txt"
 cmp raw/qualify-stock.receipt "raw/qualify-$q.receipt"
done
test "$(grep -c '^PASS$' raw/qualify-composed.txt)" -ge 2
for q in selected composed;do test "$(grep -Ec '^[0-9a-f]{64}' "raw/qualify-$q.txt")" -ge 2;done
grep -q 'count mismatch with intact payload' raw/writer-stock.txt
grep -q '^PASS$' raw/writer-blobwrite.txt
test "$(wc -l <raw/writer-standalone.sha256)" = 2
out="$stage/MA58";mkdir -p "$out"/{code,raw,patches}
cp README.md PLAN.md METHOD.md REPRODUCE.md NEXT.md SELECTION.md "$out/"
cp code/* "$out/code/"
cp patches/*.patch "$out/patches/"
cp raw/{source.sha256,scope.sha256,refs-claim.txt,refs-close.txt,overlap.txt,selected.txt,admissions.tsv,patch-*.sha256,native-*.receipt,qualify-*.receipt,*-pairs.tsv,writer-standalone.sha256} "$out/raw/"
normalize(){ sed -E "s|$PWD/tmp|<scratch>|g;s|$PWD/full|<source>|g;s|$PWD|<unit>|g"; }
for f in raw/{native-stock.txt,native-selected.txt,native-top.txt,index-qualify-*.txt,alias-prepare.txt,writer-stock.txt,writer-blobwrite.txt,qualify-*.txt};do
 normalize <"$f" >"$out/raw/${f##*/}"
done
for axis in bench independent recheck alias blob;do
 for f in raw/"$axis"-*-*.txt;do
  if [[ "$f" =~ -[0-9]+.txt$ ]];then printf '\n=== %s ===\n' "${f##*/}";normalize <"$f";fi
 done >"$out/raw/$axis-timing.log"
done
python3 code/ledgers.py "$stage" "$repo" "$parent"
printf '# ZeroS3 Dot research state\n\n- MA58 closed EFFECTIVE, %s. %s\n- Reviewed DF39 a87a40f288f58495b4ec8049522ff31cd2fb4d43 lines 90393–91192. Latest upstream observed %s.\n- Next: MA59 cold optimizer generate and actual phase attribution, starting at DF39 line 91193 or the equivalent in newest closed source. Repeated base-index evidence can drive the following LR38. No lease claimed.\n' "$at" "$(cat raw/close-note.txt)" "$upstream" >"$stage/STATE.md"
