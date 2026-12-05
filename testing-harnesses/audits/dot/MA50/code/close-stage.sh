#!/bin/bash
set -euo pipefail
repo=${1:?repo}; prior=${2:?verified audit parent}; stage=${3:?staging}; at=${4:?time}; dev=${5:?dev observation}
out="$stage/MA50"
mkdir -p "$out"/{code,raw,patches}
python3 code/report.py
cp README.md PLAN.md SCOPE.md METHOD.md REPRODUCE.md NEXT.md "$out/"
cp code/* "$out/code/"
cp patches/*.patch "$out/patches/"
cp raw/{source.sha256,scope.sha256,fixtures.sha256,independent-layout.diff,rebase-independent-AA.txt,rebase-independent-wire.txt,rebase-fixture.log,qualify-detached-oldbinary.txt,tight-stock.txt,tight-selected.txt,order-summary.tsv,native-summary.tsv,census-summary.tsv,native-stock.txt,native-combined.txt,receipts-stock.txt,receipts-selected.txt,full-stock.txt,full-selected.txt,qualify.txt,patch-verify.txt} "$out/raw/"
cp raw/exact-*.txt "$out/raw/"
for group in order nativebench census; do
 for f in "raw/$group"-*.txt;do
  printf '\n=== %s ===\n' "${f##*/}";cat "$f"
 done >"$out/raw/$group.log"
done
python3 code/ledgers.py "$stage" "$repo" "$prior"
cat >"$stage/STATE.md" <<STATE
# ZeroS3 Dot research state

- MA50 closed EFFECTIVE, $at. Identical retirement traces, native physical receipts, CDC restoration and rebase dry/apply economics. 65,536 mixed authority order removed 10.23 MB scratch/op; authentic CDC 10.23 to 6.56 MB/op; 512×24 isolated rebase census 2.60 MB to 92.94 KB/op. No on-disk byte changes.
- Closed source DF39 a87a40f288f58495b4ec8049522ff31cd2fb4d43; latest development checked $dev. All protected branches remained untouched. Prior MA49 partial 28db290f7151a2df000a7a30528be4bc2b8ef489.
- Next LR34: exact scoped dependency ownership and conservative projected reference counting, with fresh full-primary literature and actual native receipts. See MA50/NEXT.md. No active lease yet.
STATE
