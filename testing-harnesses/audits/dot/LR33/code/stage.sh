#!/bin/bash
set -euo pipefail
repo=${1:?repo}; parent=${2:?verified parent}; stage=${3:?publication staging}; at=${4:?timestamp}
out="$stage/LR33"
mkdir -p "$out"/{code,raw,patches}
cp README.md PLAN.md METHOD.md REPRODUCE.md NEXT.md SOURCES.md "$out/"
cp code/* "$out/code/"
cp patches/*.patch "$out/patches/"
cp raw/{source.sha256,platform.txt,fixtures.sha256,papers.sha256,patch-verify.txt,summary.tsv,recheck.tsv,native-candidate-plans.txt,native-reference-plans.txt,native-index.txt,qualify.txt,native-base.txt} "$out/raw/"
cp raw/{exact-*,mutation-*}.txt "$out/raw/"
for group in screen recheck short; do
 case "$group" in
  screen) files=(raw/bench-*-[123].txt);;
  recheck) files=(raw/bench-*-re[123].txt);;
  short) files=(raw/short-*.txt);;
 esac
 for f in "${files[@]}"; do
  [ -f "$f" ] || continue
  printf '\n=== %s ===\n' "${f##*/}"
  cat "$f"
 done >"$out/raw/bench-$group.log"
done
python3 code/ledgers.py "$stage" "$repo" "$parent"
cat >"$stage/STATE.md" <<STATE
# ZeroS3 Dot research state

- LR33 closed EFFECTIVE, $at. Five complete primary texts (74 pages) and exact candidate proof. On the 65,536-version dense microbench, 2.36 MB to 72 KB per call; density guard preserves baseline allocation for dense 512/1,024. Eight native snapshot-delta plans match across authentic inputs and real indexed lookup. Three proof mutants rejected, focused race and standalone pass.
- Closed source DF39 a87a40f288f58495b4ec8049522ff31cd2fb4d43; composed MA48 reference used as benchmark control. Last development observation DF40 active at 5007c546a91840b05f835444b016a61a0d6f11d0; protected branches unchanged by the audit.
- Next MA49 picks up at xdFromDw after covered row 84277 (or relocate from the same symbol against next closed reference). See LR33/NEXT.md. No lease claimed for MA49.
STATE
