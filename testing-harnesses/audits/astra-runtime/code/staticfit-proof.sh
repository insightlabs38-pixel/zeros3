#!/bin/bash
# Apply the executor alone on the frozen pin. Only the generated map
# depends on the line layout in the series. Rebuild it after applying.
set -euo pipefail
D=testing-harnesses/audits/astra-runtime
d=$(mktemp -d "${TMPDIR:?}/staticfit.XXXXXX")
pin=f668c49236441474132e17cf0bc7d65d3a42db9d
[[ $(git rev-parse "$pin:zeros3.go") == 3d05fc612d4e227357a8d0bd4158ee6c2b34d80a ]]
bash "$D/code/verify-trial.sh" DV "$d/cumulative"
export GIT_INDEX_FILE="$d/index"
git read-tree "$pin"
gzip -dc "$D/patches/alternatives/DV-staticfit.patch.gz" |awk '/^@@ /{omit=($2=="-102,65")} !omit{print}' > "$d/one"
git apply --cached --check "$d/one"
git apply --cached "$d/one"
git show :zeros3.go > "$d/zeros3.go"
python3 testing-harnesses/z4/c1/srcmap.py "$d/zeros3.go"
cmp <(sed -n '/^\/\/ 4b3\. Static-column/,/^\/\/ 4b4\. Constructed/p' "$d/zeros3.go") <(sed -n '/^\/\/ 4b3\. Static-column/,/^\/\/ 4b4\. Constructed/p' "$d/cumulative/zeros3.go")
grep -F 'const scBatch = 256' "$d/zeros3.go"
[[ $(git rev-parse :zeros3_astra_staticfit_test.go) == $(tail -1 "$D/raw/dv-source.txt") ]]
git hash-object "$d/zeros3.go"
