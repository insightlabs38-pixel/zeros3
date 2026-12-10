#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";d=$(dirname "$PWD")
exec 9>native-stage-0329.lock
flock -w 1200 9
if [ -f ma858/run.exit ] && [ "$(cat ma858/run.exit)" = 0 ];then exit 0;fi
trap 'r=$?;echo "$r" >ma858/run.exit.tmp;mv ma858/run.exit.tmp ma858/run.exit' EXIT
test "$(cat ma857/run.exit)" = 0
export PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local GOCACHE="$d/cache" TMPDIR="$PWD/ma858/tmp"
cp ma857/data/{pa_rg500,pa_zstd_v1}.parquet ma858/data/
if [ ! -s ma858/data/wide_plain.parquet ] || [ ! -s ma858/data/wide_snappy.parquet ] || [ ! -s ma858/data/wide_zstd.parquet ];then
 curl --proto '=https' -fsSL --retry 2 --connect-timeout 8 --max-time 45 https://pypi.org/pypi/pyarrow/21.0.0/json -o ma858/tmp/pyarrow.json
 expected=b7ae0bbdc8c6674259b25bef5d2a1d6af5d39d7200c819cf99e07f7dfef1c51e
 name=pyarrow-21.0.0-cp312-cp312-manylinux_2_28_x86_64.whl
 url=$(python - "$name" "$expected" <<'PY'
from pathlib import Path
import json,sys
d=json.loads(Path("ma858/tmp/pyarrow.json").read_text())
rs=[f for f in d["urls"] if f["filename"]==sys.argv[1]]
assert len(rs)==1 and rs[0]["digests"]["sha256"]==sys.argv[2]
link=rs[0]["url"]
assert link.startswith("https://files.pythonhosted.org/")
print(link)
PY
)
 printf '%s  %s\n' "$expected" "$url" >ma858/raw/wheel.txt
 curl --proto '=https' -fsSL --retry 2 --connect-timeout 7 --max-time 100 "$url" -o "ma858/tmp/$name"
 printf '%s  %s\n' "$expected" "ma858/tmp/$name" | sha256sum -c -
 python -m zipfile -e "ma858/tmp/$name" ma858/tmp/arrow-fixtures
 PYTHONPATH="$PWD/ma858/tmp/arrow-fixtures" python ma858/fixturegen.py >ma858/raw/generate.log 2>&1
 rm -r -- "ma858/tmp/arrow-fixtures"
 rm -- "ma858/tmp/$name" ma858/tmp/pyarrow.json
fi
sha256sum ma858/data/*.parquet >ma858/raw/fixtures.txt
python ma858/generate.py
gofmt -w ma858/src/{zeros3.go,ma858_test.go}
(cd ma858/src;go test -short -run '^TestMA858NativeParquetRecipeHoldouts$' -count=1 -v -timeout=200s)>ma858/raw/matrix.log 2>&1
