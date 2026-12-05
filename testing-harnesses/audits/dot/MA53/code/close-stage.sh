#!/bin/bash
set -euo pipefail
repo=${1:?repo}; parent=${2:?parent}; stage=${3:?stage}; at=${4:?time}; dev=${5:?dev}
out="$stage/MA53"
for m in all scope cost sorted ordinal write read;do
 cmp raw/native-stock.receipt "raw/native-$m.receipt"
done
for m in dir dirread; do cmp raw/dir-stock.receipt "raw/dir-$m.receipt"; done
test "$(grep -c '^PASS$' raw/qualify.txt)" -ge 2
test "$(grep -c '^[0-9a-f]\{64\}' raw/qualify.txt)" -ge 2
mkdir -p "$out"/{code,raw,patches}
cp README.md PLAN.md METHOD.md REPRODUCE.md NEXT.md "$out/"
cp code/* "$out/code/"
cp patches/*.patch "$out/patches/"
cp raw/{source.sha256,fixtures.sha256,scope.sha256,dev-head.txt,duet-head.txt,patch-*.sha256,selected-patch.sha256,selected.txt,qualify.txt,*summary.tsv,bench-pairs.tsv,admissions.tsv} "$out/raw/"
cp raw/native-*.receipt "$out/raw/"
cp raw/{ordinal-scale-proof.txt,ordinal-scale-bench.txt,cost-eviction.txt,dir-summary.tsv,dir-*.receipt,dir-exact-*.txt} "$out/raw/"
for f in raw/bench-*-*.txt;do
  printf '\n=== %s ===\n' "${f##*/}";cat "$f"
done >"$out/raw/bench-timing.log"
for f in raw/dirbench-*-*.txt;do
  printf "\n=== %s ===\n" "${f##*/}";cat "$f"
done >"$out/raw/dirbench-timing.log"
python3 code/ledgers.py "$stage" "$repo" "$parent"
cat >"$stage/STATE.md" <<STATE
# ZeroS3 Dot research state

- MA53 closed $(cat raw/verdict.txt), $at. $(cat raw/close-note.txt)
- Reviewed DF39 a87a40f288f58495b4ec8049522ff31cd2fb4d43 lines 86886–87370. Latest upstream observed at close $dev. Patch-only publication, no disk or wire format changed.
- Next MA54: similarity catalog, stage run assembly, and incremental refresh. See MA53/NEXT.md. No lease claimed.
STATE
