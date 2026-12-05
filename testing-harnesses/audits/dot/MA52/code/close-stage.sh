#!/bin/bash
set -euo pipefail
repo=${1:?repo}; parent=${2:?parent}; stage=${3:?stage}; at=${4:?time}; dev=${5:?dev}
out="$stage/MA52"
mkdir -p "$out"/{code,raw,patches}
python3 code/summarize.py >raw/summary.tsv
python3 code/alias-summary.py >raw/alias-summary.tsv
cp README.md PLAN.md METHOD.md REPRODUCE.md NEXT.md "$out/"
cp code/* "$out/code/";cp patches/*.patch "$out/patches/"
cp raw/{source.sha256,fixtures.sha256,scope.sha256,patch-verify.txt,summary.tsv,alias-summary.tsv,qualify.txt,exact-stock.txt,exact-discover.txt} "$out/raw/"
cp raw/native-*-?.receipt raw/native-*-?.txt raw/alias-scale-*.txt "$out/raw/"
for f in raw/member-*.txt;do printf '\n=== %s ===\n' "${f##*/}";cat "$f";done >"$out/raw/membership-timing.log"
python3 code/ledgers.py "$stage" "$repo" "$parent"
cat >"$stage/STATE.md" <<STATE
# ZeroS3 Dot research state

- MA52 closed EFFECTIVE, $at. 80 exact canonical typed membership controls; 5.9 MB native signed recovery allocation 21.14 to 15.60 MB loose and 21.10 to 15.55 MB grouped, stream alone. All bytes, groups, generation, peer scope and reopen receipts exact; no format or wire change. Large alias-only graph sees little effect.
- Audited closed DF39 a87a40f288f58495b4ec8049522ff31cd2fb4d43 rows 86203–86885. Latest dev observed $dev. Independent patches, actual peer receipts, regression, race and standalone available on audit/dot only.
- Next LR35: exact anchor-index construction and locality, driven by LR34 native profiling. Use newest closed source, primary modern full papers and exact actual encoding/admission tests. See MA52/NEXT.md. No lease claimed.
STATE
