#!/bin/bash
set -euo pipefail
mkdir -p tmp raw
for mode in base binary bound merge density tracked; do
 mkdir -p "$mode"
 if [ "$mode" != base ]; then cp base/go.mod "$mode/";fi
 case "$mode" in
  binary|bound|merge) python3 code/variants.py base/zeros3.go "$mode" "$mode/zeros3.go";;
  density) python3 code/density.py bound/zeros3.go density/zeros3.go;;
  tracked) python3 code/tracked.py density/zeros3.go tracked/zeros3.go;;
 esac
 cp code/{candidates,proof}_test.go "$mode/"
 if [ "$mode" = tracked ]; then
  cp code/tracked_adapter_test.go "$mode/"
  python3 - <<'PY'
from pathlib import Path
p=Path("tracked/candidates_test.go")
s=p.read_text()
a=s.index('b.ReportAllocs()')
s=s[:a]+'''if tc.s!=4 && tc.s!=5 {
                    h:=m.byKey[lr33Key]
                    m.byKey[lr33Key]=nil
                    m.historyOrdered=true
                    for _,j:=range h{m.addBase(j)}
                    if !m.historyOrdered {b.Fatal("valid ordered history refused")}
                }
                '''+s[a:]
p.write_text(s)
PY
 fi
 gofmt -w "$mode/"*.go
 (cd "$mode";go test -c -o "../tmp/$mode.test")
 cp "tmp/$mode.test" "tmp/re-$mode.test"
done
