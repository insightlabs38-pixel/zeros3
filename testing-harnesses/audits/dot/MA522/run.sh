#!/usr/bin/env bash
set -euo pipefail
d=${1:?scratch root}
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
o="$d/ma522"
test -s "$d/ma511/raw/binary.sha256"
test -s "$o/raw/dictionary-input.sha256"
(cd "$o/data"; sha256sum -c "$o/raw/dictionary-input.sha256")
for k in base native;do
 mkdir -p "$o/$k"
 test -s "$o/$k/zeros3.go" || cp -al "$d/ma511/extent/." "$o/$k/"
 cp "$o/code/ma522_native_projection_test.go" "$o/$k/"
 cp "$d/ma521/code/ma521_recipe_projection_test.go" "$o/$k/"
done
cd "$o/native"
cp zeros3.go independent.tmp; mv independent.tmp zeros3.go
git apply --no-index --check "$o/code/ma522-full-pass-partial-materialization.patch"
git apply --no-index "$o/code/ma522-full-pass-partial-materialization.patch"
sha256sum zeros3.go >"$o/raw/before-id.sha256"
# Candidate-only entry points are not part of the unmodified control package.
python3 - "$o/base/ma522_native_projection_test.go" <<'PY2'
from pathlib import Path
import sys
p=Path(sys.argv[1]);s=p.read_text()
a=s.index('func TestMA522NativeProjection')
b=s.index('func TestMA522PhysicalProjection',a)
s=s[:a]+s[b:]
s=s.replace('\n\t"reflect"', '').replace('\n\t"strings"', '')
p.write_text(s)
PY2
export GOCACHE="$d/cache-resume" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local MA492_DATA="$d/ma492/data" MA495_DATA="$d/ma495/data" MA522_DATA="$o/data"
go="$d/toolchain/go/bin/go"
ZEROS3_PRODUCER_UPDATE=1 "$go" test -run '^TestDF45ProducerIdentity$' -count=1 >"$o/raw/identity-refresh.log" 2>&1
sha256sum zeros3.go >"$o/raw/source.sha256"
for k in base native; do
 cd "$o/$k"
 "$go" test -c -o "$o/raw/$k.test" >"$o/raw/$k.compile.log" 2>&1
done
(cd "$o/raw";sha256sum base.test native.test)> "$o/raw/binaries.sha256"
cd "$o/native"
"$o/raw/native.test" -test.run '^(TestDF45ProducerIdentity|TestMA522NativeProjection|TestRepParquetParallelReplayIsExact|TestMA486RecipeIdentity|TestB10SSTKindRanges)$' -test.v -test.count=1 >"$o/raw/exact.log" 2>&1
for k in base native alias alias native base;do
 v="$k"; test "$k" != alias || v=base
 cd "$o/$v"
 GOMAXPROCS=1 "$o/raw/$v.test" -test.run '^TestMA522PhysicalProjection$' -test.v -test.count=1 >>"$o/raw/$k.bench.log" 2>&1
done
