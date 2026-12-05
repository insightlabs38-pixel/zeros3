#!/bin/bash
set -euo pipefail
repo=${1:?repo};parent=${2:?parent};stage=${3:?stage};at=${4:?time};dev=${5:?dev}
out="$stage/MA56"
for m in all scratch seen value split presize reserve prefix stack stackval stackseen splitreserve keybuf packed selected;do cmp raw/native-stock.receipt "raw/native-$m.receipt";done
for m in selected composed;do
 grep -q '^PASS$' "raw/qualify-$m.txt"
 test "$(grep -c '^[0-9a-f]\{64\}' "raw/qualify-$m.txt")" -ge 2
 grep -q '^--- PASS: TestMA56ReadCacheAfterReopen' "raw/qualify-$m.txt"
 grep -q '^--- PASS: TestMA56SoftLimitRuntime$\|^--- PASS: TestMA56SoftLimitRuntime (' "raw/qualify-$m.txt"
done
test "$(grep -c '^PASS$' raw/qualify-composed.txt)" -ge 2
mkdir -p "$out"/{code,raw,patches}
cp README.md PLAN.md METHOD.md REPRODUCE.md NEXT.md "$out/"
cp code/* "$out/code/"
cp patches/*.patch "$out/patches/"
cp raw/{source.sha256,scope.sha256,dev-head.txt,duet-head.txt,close-refs.txt,verification-environment.txt,environment.txt,prepare.txt,selected.txt,admissions.tsv,patch-*.sha256,native-*.receipt,extended-baseline.receipt,prefix-exact-*.receipt,qualify-*.receipt,*-summary.tsv,*-pairs.tsv,prefix-vs-split.tsv,stack-vs-presize-combo.tsv} "$out/raw/"
normalize() { sed -E "s|$PWD/tmp|<scratch>|g;s|$PWD/full|<source>|g;s|$PWD|<unit>|g"; }
for f in raw/{qualify-*.txt,policy-*-*.txt,extended-baseline.txt,prefix-exact-*.txt,native-stock.txt,native-selected.txt,profile-*.cpu,profile-*.alloc,profile-*.txt};do 
 normalize <"$f" >"$out/raw/${f##*/}"
done
for axis in bench prefix stack keybuf recheck;do
 for f in raw/"$axis"-*-*.txt;do
  printf '\n=== %s ===\n' "${f##*/}"; normalize <"$f"
 done >"$out/raw/$axis-timing.log"
done
python3 code/ledgers.py "$stage" "$repo" "$parent"
cat >"$stage/STATE.md" <<STATE
# ZeroS3 Dot research state

- MA56 closed $(cat raw/verdict.txt), $at. $(cat raw/close-note.txt)
- Reviewed closed DF39 a87a40f288f58495b4ec8049522ff31cd2fb4d43 lines 88660–89562, plus adjacent read-cost/cache callers. Latest upstream observed $dev. Independent experiments and tested patch composition are only on audit/dot.
- Next LR37: exact persisted read-cost value compression with native file controls. Next implementation range begins at DF39 line 89564 or the equivalent on the newest closed pin. See MA56/NEXT.md. No lease claimed.
STATE
