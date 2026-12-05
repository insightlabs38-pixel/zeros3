#!/bin/bash
set -euo pipefail
repo=${1:?repo};parent=${2:?parent};stage=${3:?stage};at=${4:?time};dev=${5:?dev}
out="$stage/LR36"
for m in heap tree tree16 tree16fast tree16fastcompact selected;do
 cmp raw/native-stock.receipt "raw/native-$m.receipt"
done
cmp raw/legacy-stock.receipt raw/legacy-selected.receipt
for m in tree16 tree16fast tree16fastcompact;do
 diff -u raw/legacy-stock.receipt <(grep -oE 'LR36LEGACY .*' "raw/native-$m.txt")
done
grep -Fq 'LR36CRC checked=114' raw/qualify.txt
test "$(grep -c '^PASS$' raw/qualify.txt)" -ge 2
test "$(grep -c '^[0-9a-f]\{64\}' raw/qualify.txt)" -ge 2
mkdir -p "$out"/{code,raw,patches}
cp README.md PLAN.md SOURCES.md METHOD.md REPRODUCE.md NEXT.md "$out/"
cp code/* "$out/code/";cp patches/*.patch "$out/patches/"
cp raw/{source.sha256,papers.sha256,dev-head.txt,selected.txt,admissions.tsv,patch-*.sha256,qualify.txt,qualify-integrity.txt,native-*.receipt,legacy-*.receipt,native-stock.txt,native-tree16.txt,native-tree16fast.txt,native-tree16fastcompact.txt,*-summary.tsv,*-pairs.tsv} "$out/raw/"
for axis in bench legacy;do
 for f in raw/"$axis"-*-*.txt;do
  printf '\n=== %s ===\n' "${f##*/}"; cat "$f"
 done >"$out/raw/$axis-timing.log"
done
python3 code/ledgers.py "$stage" "$repo" "$parent"
cat >"$stage/STATE.md" <<STATE
# ZeroS3 Dot research state

- LR36 closed EFFECTIVE, $at. $(cat raw/close-note.txt)
- Baseline MA54 composed on closed DF39; latest upstream observed $dev. Seven primary PDFs (124 pages), exact native evidence and standalone candidate patches preserved on audit/dot only.
- Next MA55: similarity catalog reuse, tombstones, and publication fences starting after DF39 line 88048. See LR36/NEXT.md. No lease claimed.
STATE
