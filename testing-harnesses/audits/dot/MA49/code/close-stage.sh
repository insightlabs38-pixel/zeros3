#!/bin/bash
set -euo pipefail
repo=${1:?repo}; previous=${2:?audit parent}; stage=${3:?staging}; when=${4:?closure time}; dev=${5:?development ref}
out="$stage/MA49"
mkdir -p "$out"/{code,raw,patches}
python3 code/report.py
cp README.md SCOPE.md METHOD.md REPRODUCE.md NEXT.md PLAN.md "$out/"
cp code/* "$out/code/"
cp patches/*.patch "$out/patches/"
cp raw/{screen.tsv,codec.tsv,native-summary.tsv,cpu-summary.tsv,native-plans-stock.txt,native-plans-selected.txt,nativex-stock.txt,nativex-selected.txt,qualify.txt,patch-verify.txt,source.sha256,scope.sha256,fixtures.sha256,selected-modes.txt} "$out/raw/"
cp raw/exact-*.txt "$out/raw/"
for group in bench codec nativebench cpurecheck; do
 for f in raw/"$group"-*.txt;do
  printf '\n=== %s ===\n' "${f##*/}";cat "$f"
 done >"$out/raw/$group.log"
done
python3 code/ledgers.py "$stage" "$repo" "$previous"
cat >"$stage/STATE.md" <<STATE
# ZeroS3 Dot research state

- MA49 closed PARTIAL, $when. Scoped exact multi-base refinement, repeated metadata pricing and serial recompressed estimator workspace save allocations; native CPU recheck did not improve, so composition is not recommended by default. Four crossed native plan dry/apply pairs match both physical price models and grouped/loose layouts. Native reconstructed snapshots, availability/refusal and focused race/standalone checks passed.
- Pinned DF39 a87a40f288f58495b4ec8049522ff31cd2fb4d43, current development observed $dev. Audit changes remain confined to audit/dot; LR33 closed 4bf0626f3b276c843a801cb8558a595c1a07b639.
- Next MA50 starts at authPinFor after 84952, covering revert and authority physical accounting. See MA49/NEXT.md. No lease is claimed yet.
STATE
