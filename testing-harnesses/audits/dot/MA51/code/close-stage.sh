#!/bin/bash
set -euo pipefail
repo=${1:?repo}; parent=${2:?parent}; stage=${3:?stage}; at=${4:?time}; dev=${5:?upstream}
out="$stage/MA51"
mkdir -p "$out"/{code,raw,patches}
cp README.md PLAN.md METHOD.md REPRODUCE.md NEXT.md "$out/"
cp code/* "$out/code/";cp patches/*.patch "$out/patches/"
cp raw/{source.sha256,scope.sha256,fixtures.sha256,patch-verify.txt,native-stock.txt,native-combined.txt,native-stock.receipt,native-combined.receipt,qualify.txt,qualify-detached-oldbinary.txt} "$out/raw/"
cp raw/exact-*.txt "$out/raw/"
for kind in cost import;do
 for f in "raw/$kind"-*.txt;do printf '\n=== %s ===\n' "${f##*/}";cat "$f";done >"$out/raw/$kind.log"
done
python3 code/ledgers.py "$stage" "$repo" "$parent"
cat >"$stage/STATE.md" <<STATE
# ZeroS3 Dot research state

- MA51 closed EFFECTIVE, $at. Exact isolated wire planning 48.84 MB to 355 KB at 512×324; native import 20.32 to 15.25 MB allocated. Four exact grouped/loose thin/full transfer receipts, old/new peer fallback, restart, proof, focused race and one-file build. No transfer byte or format change.
- Pinned DF39 a87a40f288f58495b4ec8049522ff31cd2fb4d43; development last checked $dev. Last literature close LR34 partial a3f2c029229d9f7480f690542f465acf608f4a4e.
- Next MA52 exact peer recovery and repair staging, start recoverAuthorityFromPeer after DF39 row 86202 (relocate on newest closed source). No open lease.
STATE
