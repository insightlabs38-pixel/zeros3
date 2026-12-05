#!/bin/bash
set -euo pipefail
repo=${1:?repo}; parent=${2:?parent}; stage=${3:?stage}; at=${4:?time}; dev=${5:?latest upstream}
out="$stage/LR34"
mkdir -p "$out"/{code,raw,patches}
cp README.md PLAN.md METHOD.md SOURCES.md NEXT.md REPRODUCE.md "$out/"
cp code/* "$out/code/"
cp patches/*.patch "$out/patches/"
cp raw/{papers.sha256,source.sha256,patch-verify.txt,kernel-summary.tsv,native-summary.tsv,profile-baseline.txt,profile-project.txt,qualify.txt,prep-thin.txt,prep-wide.txt} "$out/raw/"
cp raw/exact-*.txt raw/native-thin-*.txt raw/wide-applied-*.receipt "$out/raw/"
cp raw/native-wide-{baseline,saturate,project}.txt "$out/raw/"
for group in kernel native;do
 for f in raw/"$group"-*[123].txt;do
  printf '\n=== %s ===\n' "${f##*/}";cat "$f"
 done >"$out/raw/$group-timing.log"
done
python3 code/ledgers.py "$stage" "$repo" "$parent"
cat >"$stage/STATE.md" <<STATE
# ZeroS3 Dot research state

- LR34 closed PARTIAL, $at. Five new full 2026 primary PDFs (89 pages), 178 exact ownership checks/1,225,846 matched classes. Projected sparse kernel 25.18 MB to 37.8 KB/op; native 517-body rebase 28.279 to 28.190 MB/op with matching full declared prices and applied proof. No default.
- Native rebase profile anchor insertMixed about 35–36% sampled CPU; measured depth rather than recommending projection for end-to-end performance. Baseline DF39 plus qualified MA50 (65737a259ed11e76cf064fc56126ac715593a2ff); current dev observation $dev.
- Next MA51: resume contiguous authority closure and transfer audit from authClosureOrder, conditioned on the newest closed source. See LR34/NEXT.md. No lease claimed yet.
STATE
