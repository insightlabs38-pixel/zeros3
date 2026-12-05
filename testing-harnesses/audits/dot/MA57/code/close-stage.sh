#!/bin/bash
set -euo pipefail
repo=${1:?repo};parent=${2:?parent};stage=${3:?stage};at=${4:?time};upstream=${5:?upstream}
for m in all dirty shadow edges stack seenmap epoch probe whole lazy reuse wholebound wholegate layout selected;do cmp raw/native-stock.receipt "raw/native-$m.receipt";done
grep -q '^PASS$' raw/qualify-selected.txt
test "$(grep -c '^PASS$' raw/qualify-composed.txt)" -ge 2
grep -q '^--- PASS: TestMA57NativeLayoutBits' raw/native-layout.txt
test "$(grep -Ec '^[0-9a-f]{64}' raw/layout-standalone.txt)" -ge 2
grep -q '^--- PASS: TestMA57TouchLifetime' raw/qualify-composed.txt
grep -q '^--- PASS: TestMA57EpochWrap' raw/qualify-composed.txt
grep -q '^--- PASS: TestMA57WholePriceCachePolicy' raw/qualify-selected.txt
for m in selected composed;do
  grep -q '^equal_changes=True warm_read_hits=56$' "raw/cli-$m-differences.txt"
  test "$(wc -l <"raw/cli-$m-differences.txt")" = 1
done
out="$stage/MA57";mkdir -p "$out"/{code,raw,patches}
cp README.md PLAN.md METHOD.md REPRODUCE.md NEXT.md "$out/"
cp code/* "$out/code/"
cp patches/*.patch "$out/patches/"
cp raw/{source.sha256,scope.sha256,refs-claim.txt,refs-close.txt,overlap.txt,selected.txt,selection-decision.tsv,admissions.tsv,patch-*.sha256,native-*.receipt,qualify-*.receipt,*-pairs.tsv,policy-exits.txt,layout-exact.txt,cli-*-differences.txt,profile-*.cpu,profile-*.alloc} "$out/raw/"
normalize(){ sed -E "s|$PWD/tmp|<scratch>|g;s|$PWD/full|<source>|g;s|$PWD|<unit>|g"; }
for f in raw/{native-stock.txt,native-selected.txt,native-layout.txt,policy-stock.txt,policy-wholegate.txt,qualify-*.txt,profile-stock.txt,profile-selected.txt,layout-standalone.txt};do
 normalize <"$f" >"$out/raw/${f##*/}"
done
for axis in bench layout stamps touch nativeLayout recheck;do
 for f in raw/"$axis"-*-*.txt;do
  if [[ "$f" =~ -[0-9]+.txt$ ]];then printf '\n=== %s ===\n' "${f##*/}";normalize <"$f";fi
 done >"$out/raw/$axis-timing.log"
done
python3 code/ledgers.py "$stage" "$repo" "$parent"
printf '# ZeroS3 Dot research state\n\n- MA57 closed EFFECTIVE, %s. %s\n- Reviewed DF39 a87a40f288f58495b4ec8049522ff31cd2fb4d43 lines 89563–90392. Latest upstream observed %s. Sparse placement remains experimental.\n- Next MA58: authority graph construction and initial option/closure discovery from rgBuild at DF39 line 90393 or equivalent on newest closed pin. No lease claimed.\n' "$at" "$(cat raw/close-note.txt)" "$upstream" >"$stage/STATE.md"
