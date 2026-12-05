#!/bin/bash
set -euo pipefail
mkdir -p "tmp/ordinal-scale"
cp base/go.mod code/ordinal-scale_test.go tmp/ordinal-scale/
python3 code/variants.py base/zeros3.go tmp/ordinal-scale-source.go ordinal
python3 - <<'PY'
from pathlib import Path
s=Path("tmp/ordinal-scale-source.go").read_text()
a=s.index("type authVLoc struct")
b=s.index("// authVirtualIndex maps",a)
Path("tmp/ordinal-scale/locator.go").write_text("package main\n\n"+s[a:b])
PY
(cd tmp/ordinal-scale;go test -c -o "../ordinal-scale.test")
tmp/ordinal-scale.test -test.v -test.run '^TestMA53ScaleExact$' >raw/ordinal-scale-proof.txt
for p in 2 5 2;do
 GOMAXPROCS=1 taskset -c "$p" tmp/ordinal-scale.test -test.run '^$' -test.bench '^BenchmarkMA53Scale$' -test.benchmem -test.benchtime 120ms
done >raw/ordinal-scale-bench.txt
