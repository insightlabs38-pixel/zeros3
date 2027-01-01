#!/usr/bin/env bash
# Re-create exact NONE outputs for 5055 only. No mutation of prior 5040 receipts.
set -euo pipefail
r=$(realpath "$(dirname "$0")/..");cd "$r"
base=/workspace/scratch/59970b1bf780
export PATH="$base/zs-dot.xdz0Ui/toolchain/go/bin:$PATH" GOTOOLCHAIN=local GOPROXY=off GOMAXPROCS=2 GOGC=35 GOCACHE=/tmp/zs-dec31-gocache TMPDIR=/tmp/zs-native-stage-dec31 ZS_SELECT5039=/tmp/zs-select5039 ZS_SELECT5040=/tmp/zs-select5040 ZS_SELECT5039_ORACLE="$r/studies/5039/out/reference.jsonl"
mkdir -p "$TMPDIR" "$GOCACHE" "$ZS_SELECT5040"
exec 9>/tmp/native-stage-0329.lock;flock 9
w=$(mktemp -d "$TMPDIR/replay5040-stock.XXXXXX");trap 'rm -rf -- "$w"' EXIT
python studies/5040/instrument.py owner243/zeros3.go "$w/zeros3.go"
test "$(git hash-object "$w/zeros3.go")" = "$(cat studies/5040/out/instrumented-engine.txt)"
python - "$w" <<'PY'
from pathlib import Path
import sys
p=Path('studies/5040/reference_test.go').read_text()
a='{{"none", repPQCodecNone}, {"snappy", repPQCodecSnappy}, {"gzip", repPQCodecGzip}, {"zstd", repPQCodecZstd}}'
assert p.count(a)==1
Path(sys.argv[1]+'/reference_test.go').write_text(p.replace(a,'{{"none", repPQCodecNone}}'))
PY
cp owner_helpers1467_test.go "$w/"
(cd "$w";go test -v -timeout 20m -run '^TestParquetRewrittenCodec5040$' zeros3.go owner_helpers1467_test.go reference_test.go)
python - <<'PY'
import json,pathlib,hashlib
rows=[json.loads(l) for l in pathlib.Path('studies/5040/out/external.jsonl').read_text().splitlines()]
n=0
for x in rows:
 if x['file'].endswith('-none.parquet'):
  p=pathlib.Path('/tmp/zs-select5040')/x['file'];assert hashlib.sha256(p.read_bytes()).hexdigest()==x['wire_sha'],p;n+=1
assert n==24
print('24 exact stock output bytes recreated')
PY
