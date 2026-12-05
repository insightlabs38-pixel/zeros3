#!/bin/bash
set -euo pipefail
mkdir -p variants/paged tmp raw
python3 code/paged.py base/zeros3.go variants/paged/zeros3.go
cp base/go.mod code/paged_budget_test.go variants/paged/
python3 - <<'PY'
from pathlib import Path
s=Path("code/anchor_test.go").read_text()
a="func lr35Words(x *dwDcoreIndex) []uint64 { return x.table }"
assert s.count(a)==1
s=s.replace(a,'''func lr35Words(x *dwDcoreIndex) []uint64 {
 if len(x.pages)==0{return x.table}
 r:=make([]uint64,int(x.tmask+1))
 for i:=range r {r[i]=x.anchorSlot(uint64(i))}
 return r
}''')
Path("variants/paged/anchor_test.go").write_text(s)
PY
(cd variants/paged;gofmt -w *.go;go test -c -o ../../tmp/paged.test)
tmp/paged.test -test.v -test.run '^TestLR35' >raw/exact-paged.txt
diff -u <(grep -o 'LR35ANCHOR .*' raw/exact-stock.txt) <(grep -o 'LR35ANCHOR .*' raw/exact-paged.txt)
