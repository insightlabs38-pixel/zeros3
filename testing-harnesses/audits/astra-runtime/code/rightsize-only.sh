#!/bin/bash
# Isolate just the allocation policy and named test against DF143.
set -euo pipefail
D=testing-harnesses/audits/astra-runtime
pin=f668c49236441474132e17cf0bc7d65d3a42db9d
base=$PWD
d=$(mktemp -d "${TMPDIR:?}/rightsize.XXXXXX")
bash "$D/code/verify-trial.sh" DM "$d/variant" >&2
export GIT_DIR=$(git rev-parse --absolute-git-dir)
export GIT_WORK_TREE=$d GIT_INDEX_FILE=$d/index
cd "$d"
git read-tree "$pin"
git checkout-index -- zeros3.go
[[ $(git hash-object zeros3.go) == 3d05fc612d4e227357a8d0bd4158ee6c2b34d80a ]]
f=zeros3_astra_rightsize_test.go
cp "variant/$f" "$f"
python3 - <<'PY'
from pathlib import Path
p=Path("zeros3.go")
old=p.read_text()
trial=Path("variant/zeros3.go").read_text()
def body(s):
    i=s.index("func runBufClass(")
    return s[i:s.index("func getRunBuf(",i)]
assert old.count(body(old))==1 and body(old)!=body(trial)
p.write_text(old.replace(body(old),body(trial)))
PY
python3 "$base/testing-harnesses/z4/c1/srcmap.py" zeros3.go
for file in variant/zeros3.go zeros3.go;do
 sed -n '/^func runBufClass(/,/^\/\/ ---- the pack descriptor cache/p' "$file" > "$file.body"
done
test -s zeros3.go.body
cmp variant/zeros3.go.body zeros3.go.body
git add -- zeros3.go "$f"
git diff --cached --check "$pin"
git diff --cached --full-index "$pin" -- zeros3.go "$f" > change
git read-tree "$pin"
git apply --cached --check change
git apply --cached change
git ls-files --stage zeros3.go "$f" >&2
cat change
