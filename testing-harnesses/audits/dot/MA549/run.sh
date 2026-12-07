#!/usr/bin/env bash
set -euo pipefail
d=${1:?scratch root}; o="$d/ma549"; q="$d/ma522"
exec 9>"$d/.small-native-compiler.lock"; flock 9
python3 - "$d/cache-resume" <<'PY'
from pathlib import Path
import re, sys, time
now=time.time(); files=[]
for f in Path(sys.argv[1]).glob("*/*-d"):
    if not re.fullmatch(r"[a-f0-9]{64}-d",f.name): continue
    t=f.stat()
    if t.st_size < 12<<20 or now-t.st_mtime<45*60 or now-t.st_atime<20*60: continue
    with f.open("rb") as r:
        if r.read(8)!=b"!<arch>\n": continue
    files.append((t.st_atime,t.st_size,f))
n=0
for _,b,f in sorted(files):
    f.unlink()
    n+=b
    if n>=1000<<20: break
print(f"Old native archive cache reclaimed: {n} bytes")
PY
mkdir -p "$o/raw"
for k in base native; do
 mkdir -p "$o/$k"
 test -s "$o/$k/zeros3.go" || cp -al "$d/ma541/native/." "$o/$k/"
 cp "$q/code/ma522_native_projection_test.go" "$o/$k/"
 python3 - "$o/$k/ma522_native_projection_test.go" <<'PY'
from pathlib import Path
import sys
p=Path(sys.argv[1]);s=p.read_text()
a=s.index('func TestMA522NativeProjection')
b=s.index('func TestMA522PhysicalProjection',a)
s=s[:a]+s[b:]
s=s.replace('\n\t"reflect"', '').replace('\n\t"strings"', '')
p.write_text(s)
PY
done
cd "$o/native"
sha256sum -c "$d/ma541/raw/source.sha256"
cp zeros3.go independent.tmp; mv independent.tmp zeros3.go
git apply --no-index --check "$o/code/ma537-compact-segment-layout.patch"
git apply --no-index "$o/code/ma537-compact-segment-layout.patch"
git apply --no-index --check "$o/code/ma545-layout-field-view.patch"
git apply --no-index "$o/code/ma545-layout-field-view.patch"
sha256sum zeros3.go >"$o/raw/before-id.sha256"
cp "$o/code/ma537_segment_layout_test.go" .
export MA538_INPUTS="$d/ma541/input" MA534_INPUTS="$d/ma541/input" MA541_RACE_SCOPE=small
export GOCACHE="$d/cache-resume" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local MA492_DATA="$d/ma492/data" MA495_DATA="$d/ma495/data" MA522_DATA="$q/data" MA504_INPUT="$d/ma504/data"
go="$d/toolchain/go/bin/go"
ZEROS3_PRODUCER_UPDATE=1 "$go" test -run '^TestDF45ProducerIdentity$' -count=1 >"$o/raw/identity-refresh.log" 2>&1
sha256sum zeros3.go >"$o/raw/source.sha256"
for k in base native; do
 cd "$o/$k"
 "$go" test -c -o "$o/raw/$k.test" >"$o/raw/$k.compile.log" 2>&1
done
(cd "$o/raw";sha256sum base.test native.test)> "$o/raw/binaries.sha256"
cd "$o/native"
"$o/raw/native.test" -test.run '^(TestDF45ProducerIdentity|TestMA537Layouts|TestMA524PlainValueCapacity|TestRepParquetParallelReplayIsExact|TestMA486RecipeIdentity|TestB10SSTKindRanges|TestMA519UnitReaderParity|TestMA504MultiblockExtent)$' -test.v -test.count=1 >"$o/raw/exact.log" 2>&1
for k in base native alias alias native base;do
 v="$k"; test "$k" != alias || v=base
 cd "$o/$v"
 GOMAXPROCS=1 "$o/raw/$v.test" -test.run '^TestMA522PhysicalProjection$' -test.v -test.count=1 >>"$o/raw/$k.bench.log" 2>&1
done
python3 "$q/code/summarize.py" "$o/raw" MA522 >"$o/raw/summary.tsv"
for k in base native alias alias native base; do
 v="$k"; test "$k" != alias || v=base
 cd "$o/$v"
 for f in "$MA492_DATA/har-16-uncompressed.parquet" "$MA492_DATA/har-128-zstd.parquet" "$MA492_DATA/har-561-uncompressed.parquet" "testing-harnesses/z3/parquetz3/testdata/pa_delta.parquet"; do
   MA503_FIXTURE="$f" GOMAXPROCS=1 "$o/raw/$v.test" -test.run '^$' -test.bench '^BenchmarkMA503ParquetProducer$' -test.benchtime=3x -test.v -test.count=1 >>"$o/raw/$k.producer.log" 2>&1
 done
done
python3 "$o/code/summarize_producer.py" "$o/raw" >"$o/raw/producer-summary.tsv"
cd "$o/native"
"$o/raw/native.test" -test.run '^(TestMA534FrontcodedPoints|TestMA538RealNamespacePoints|TestNamespaceCheckpointMatchesHistoryMultipartAndTail|TestMA533SignedNativeRanges)$' -test.v -test.count=1 >"$o/raw/signed-and-namespace-exact.log" 2>&1
