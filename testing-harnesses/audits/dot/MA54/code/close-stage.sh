#!/bin/bash
set -euo pipefail
repo=${1:?repo};parent=${2:?parent};stage=${3:?stage};at=${4:?time};dev=${5:?dev}
out="$stage/MA54"
for m in all roots visit memo bin merge stream visitstream selected composed;do
 cmp raw/native-stock.receipt "raw/native-$m.receipt"
done
grep -q '^PASS$' raw/qualify-selected.txt
test "$(grep -c '^PASS$' raw/qualify-composed.txt)" -ge 2
for m in selected composed;do
 test "$(grep -c '^[0-9a-f]\{64\}' "raw/qualify-$m.txt")" -ge 2
 test "$(grep -c 'MA54GATE ' "raw/qualify-$m.txt")" = 4
done
mkdir -p "$out"/{code,raw,patches}
cp README.md PLAN.md METHOD.md REPRODUCE.md NEXT.md "$out/"
cp code/* "$out/code/";cp patches/*.patch "$out/patches/"
cp raw/{source.sha256,scope.sha256,fixtures.sha256,dev-head.txt,duet-head.txt,prepare.txt,selected.txt,admissions.tsv,patch-*.sha256,qualify-selected.txt,qualify-composed.txt,native-*.receipt,native-stock.txt,native-selected.txt,*-summary.tsv,*-pairs.tsv} "$out/raw/"
for axis in bench stream recheck;do
 for f in raw/"$axis"-*-*.txt;do
  printf '\n=== %s ===\n' "${f##*/}"; cat "$f"
 done >"$out/raw/$axis-timing.log"
done
python3 code/ledgers.py "$stage" "$repo" "$parent"
cat >"$stage/STATE.md" <<STATE
# ZeroS3 Dot research state

- MA54 closed EFFECTIVE, $at. $(cat raw/close-note.txt)
- Audited closed DF39 a87a40f288f58495b4ec8049522ff31cd2fb4d43 rows 87371–88048. Latest upstream observed $dev. Separate tried patches and selected/composed validation live only on audit/dot.
- Next LR36: exact bounded immutable run compaction and memory/locality, including recent complete primary research and real file-compaction experiments. See MA54/NEXT.md. No lease claimed.
STATE
