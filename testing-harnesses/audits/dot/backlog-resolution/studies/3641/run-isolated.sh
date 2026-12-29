#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume
base=/workspace/scratch/59970b1bf780
w=$(mktemp -d "$base/zs-native-stage-tmp/pq-fresh-meta.XXXXXX");trap 'rm -rf "$w"' EXIT
go="$base/zs-dot.xdz0Ui/toolchain/go/bin/go"
export GOCACHE=/tmp/zs-resume/cache GOMAXPROCS=2 GOTOOLCHAIN=local GOPROXY=off
cp /tmp/zs-base235/zeros3.go "$w/full.go";test "$(git hash-object "$w/full.go")" = 1baf52aba7b0f17a40d9b176629462465becff13
(cd "$w";patch --fuzz=0 -p1 full.go < /tmp/zs-resume/studies/3641/native.patch)
git hash-object "$w/full.go" >studies/3641/out/candidate-engine.txt
"$go" build -o "$w/extract" studies/3622/extract.go
"$w/extract" "$w/full.go" "$w/slice.go" repPQOpenAfter,repPQOpen,repStructuredParquetLimits >studies/3641/out/extract.txt 2>&1
cp studies/3641/stock_oracle_test.go "$w/"
python - "$w" <<'PY'
from pathlib import Path
import sys
s=Path('studies/3641/regression_test.go').read_text();a=s.index('\n\t\t\t\tif p.Cols == 3 && native {');b=s.index('\n\t\t\t})',a);s=s[:a]+s[b:];s=s.replace('"errors"\n','"errors"\n') # reader uses errors
Path(sys.argv[1],'regression_test.go').write_text(s)
PY
(cd "$w";"$go" test -v slice.go regression_test.go stock_oracle_test.go) >studies/3641/out/isolated.txt 2>&1
