#!/bin/bash
set -euo pipefail
repo=${1:?repo};parent=${2:?parent};stage=${3:?stage};at=${4:?time};dev=${5:?dev}
out="$stage/MA55"
for m in all tomb ret reuse verify merge lookup selected composed;do
 cmp raw/native-stock.receipt "raw/native-$m.receipt"
done
grep -q '^PASS$' raw/qualify-selected.txt
test "$(grep -c '^PASS$' raw/qualify-composed.txt)" -ge 2
for m in selected composed;do
 test "$(grep -c '^[0-9a-f]\{64\}' "raw/qualify-$m.txt")" -ge 2
 test "$(grep -c 'MA55BADCAT ' "raw/qualify-$m.txt")" = 5
 grep -q "^--- PASS: TestMA55EmptyPostingWindow" "raw/qualify-$m.txt"
done
mkdir -p "$out"/{code,raw,patches}
cp README.md PLAN.md METHOD.md REPRODUCE.md NEXT.md "$out/"
cp code/* "$out/code/"; cp patches/*.patch "$out/patches/"
cp raw/{source.sha256,scope.sha256,dev-head.txt,duet-head.txt,selected.txt,admissions.tsv,patch-*.sha256,qualify-selected.txt,qualify-composed.txt,native-*.receipt,native-stock.txt,native-selected.txt,alloc-query.txt,alloc-query-lines.txt,query-profile-run.txt,*-summary.tsv,*-pairs.tsv} "$out/raw/"
for f in raw/bench-*-*.txt;do
  printf '\n=== %s ===\n' "${f##*/}"; cat "$f"
done >"$out/raw/bench-timing.log"
for f in raw/query-*-*.txt;do
 if [[ "$f" =~ -[0-9]+.txt$ ]];then printf "\n=== %s ===\n" "${f##*/}";cat "$f";fi
done >"$out/raw/query-timing.log"
if compgen -G 'raw/recheck-*-*.txt' >/dev/null;then
 for f in raw/recheck-*-*.txt;do printf '\n=== %s ===\n' "${f##*/}";cat "$f";done >"$out/raw/recheck-timing.log"
fi
python3 code/ledgers.py "$stage" "$repo" "$parent"
cat >"$stage/STATE.md" <<STATE
# ZeroS3 Dot research state

- MA55 closed $(cat raw/verdict.txt), $at. $(cat raw/close-note.txt)
- Reviewed closed DF39 a87a40f288f58495b4ec8049522ff31cd2fb4d43 lines 88049–88659, plus adjacent lookup helpers. Latest upstream observed $dev. Independent experiments and tested patch composition are only on audit/dot.
- Next MA56: offline authority memory controls and command-entry work, starting at authSoftLimit or its equivalent on the latest closed pin. See MA55/NEXT.md. No lease claimed.
STATE
