#!/bin/bash
# Apply only the run allocator and its named test to DF143, before
# serial scratch and flight ownership introduce additional call sites.
set -euo pipefail
D=testing-harnesses/audits/astra-runtime
pin=f668c49236441474132e17cf0bc7d65d3a42db9d
base=$PWD
d=$(mktemp -d "${TMPDIR:?}/exchange.XXXXXX")
bash "$D/code/verify-trial.sh" DK "$d/variant" >&2
export GIT_DIR=$(git rev-parse --absolute-git-dir)
export GIT_WORK_TREE=$d GIT_INDEX_FILE=$d/index
cd "$d"
git read-tree "$pin"
git checkout-index -- zeros3.go
[[ $(git hash-object zeros3.go) == 3d05fc612d4e227357a8d0bd4158ee6c2b34d80a ]]
f=zeros3_astra_exchange_test.go
cp "variant/$f" "$f"
python3 - <<'PY'
from pathlib import Path
p=Path('zeros3.go')
old=p.read_text()
trial=Path('variant/zeros3.go').read_text()
marker='// ---- the pack descriptor cache'
section=trial[trial.index('// Pack inputs and decoded records'):trial.index(marker)]
s=old[:old.index('// Run buffers are recycled')]+section+old[old.index(marker):]
assert '"weak"' not in old
s=s.replace('\n\t"time"\n','\n\t"time"\n\t"weak"\n')
for name in ('packRunBufs','packRunArenas'):
    s=s.replace('putRunBuf(&'+name+', ','putRunBuf(')
s=s.replace('getRunBuf(&packRunBufs, int(size), packRunMaxStored)','getRunBuf(int(size))')
s=s.replace('getRunBuf(&packRunArenas, inflate, packRunMaxLogical)','getRunBuf(inflate)')
assert 'packRunBufs' not in s and 'packRunArenas' not in s and s.count('getRunBuf(')==3
p.write_text(s)
PY
gofmt -w zeros3.go
python3 "$base/testing-harnesses/z4/c1/srcmap.py" zeros3.go
for file in variant/zeros3.go zeros3.go;do
 sed -n '/^\/\/ Pack inputs and decoded records/,/^\/\/ ---- the pack descriptor cache/p' "$file" > "$file.body"
 grep -Fx '	"weak"' "$file" >&2
done
cmp variant/zeros3.go.body zeros3.go.body
test -s zeros3.go.body
git add -- zeros3.go "$f"
git diff --cached --check "$pin"
git diff --cached --full-index "$pin" -- zeros3.go "$f" > change
git read-tree "$pin"
git apply --cached --check change
git apply --cached change
git ls-files --stage zeros3.go "$f" >&2
cat change
