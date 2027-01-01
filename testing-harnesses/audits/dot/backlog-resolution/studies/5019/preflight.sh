#!/usr/bin/env bash
# Identity codec preflight validates type/geometry staging only, not native compression.
set -euo pipefail
r=$(realpath "$(dirname "$0")/../..");cd "$r"
base=/workspace/scratch/59970b1bf780
export PATH="$base/zs-dot.xdz0Ui/toolchain/go/bin:$PATH" GOCACHE=/tmp/zs-sidecar5015-cache GOTOOLCHAIN=local GOPROXY=off GOMAXPROCS=1 GOGC=50 ZS_COMPLEX4998="$r/fixtures/complex4998" ZS_COMPLEX5019_ORACLE="$r/studies/5019/out/source.jsonl"
test "$(git hash-object replay4933/zeros3.go)" = f3200c5f9813542b52085d86d05bcacd4bc1c9a2
w=$(mktemp -d /tmp/zs-complex-preflight.XXXXXX);trap 'rm -rf -- "$w"' EXIT
export STAGE="$w"
python - <<'PY'
from pathlib import Path
import os
s=Path('replay4933/zeros3.go').read_text();a=s.index('type SparseFloatArchiveSpec struct');b=s[a:]
assert b.rstrip().endswith('return nil\n}')
Path(os.environ['STAGE'],'zeros3.go').write_text('''package main
import("bytes";"context";"crypto/sha256";"encoding/binary";"fmt";"hash";"io";"math";"sort")
func arrayZstd(p []byte,checksum bool)[]byte{return bytes.Clone(p)}
func arrayUnzstd(p []byte,want int64)([]byte,error){if int64(len(p))!=want{return nil,fmt.Errorf("identity codec length")};return bytes.Clone(p),nil}
'''+b+'\n'+Path('studies/5019/implementation.go.txt').read_text())
PY
cp studies/5019/{regression_test.go,stock_oracle_test.go} "$w/"
go test -v -run '^TestSparseComplexArchive(5019|Limits5019)$' "$w"/*.go
