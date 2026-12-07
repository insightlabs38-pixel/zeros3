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
o="$d/ma529"
w="$d/ma525"
q="$d/ma522"
test -s "$d/ma519/raw/standalone.sha256"
test -s "$q/raw/summary.tsv"
test -s "$q/raw/dictionary-input.sha256"
(cd "$q/data"; sha256sum -c "$q/raw/dictionary-input.sha256")
for k in base native;do
 mkdir -p "$o/$k"
 test -s "$o/$k/zeros3.go" || cp -al "$d/ma519/native/." "$o/$k/"
 cp "$q/code/ma522_native_projection_test.go" "$o/$k/"
 cp "$d/ma521/code/ma521_recipe_projection_test.go" "$o/$k/"
 cp "$w/code/ma525_narrow_control_linux_test.go" "$o/$k/"
done
cd "$o/native"
sha256sum -c "$d/ma519/raw/source.sha256"
cp zeros3.go independent.tmp; mv independent.tmp zeros3.go
git apply --no-index --check "$o/code/ma529-projection-outside-common-frame.patch"
git apply --no-index "$o/code/ma529-projection-outside-common-frame.patch"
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
export GOCACHE="$d/cache-resume" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local MA492_DATA="$d/ma492/data" MA495_DATA="$d/ma495/data" MA522_DATA="$q/data" MA504_INPUT="$d/ma504/data"
go="$d/toolchain/go/bin/go"
ZEROS3_PRODUCER_UPDATE=1 "$go" test -run '^TestDF45ProducerIdentity$' -count=1 >"$o/raw/identity-refresh.log" 2>&1
sha256sum zeros3.go >"$o/raw/source.sha256"
for k in base native; do
 cd "$o/$k"
 "$go" test -c -o "$o/raw/$k.test" >"$o/raw/$k.compile.log" 2>&1
done
(cd "$o/raw";sha256sum base.test native.test)> "$o/raw/binaries.sha256"
python3 - "$go" "$o/raw" >"$o/raw/stack-frame.tsv" <<'PY2'
import sys, subprocess, re
from pathlib import Path
go,p=sys.argv[1:]
print("binary\tfunction\tlocalStackBytes")
for v in ("base","native"):
    f=str(Path(p)/f"{v}.test")
    for name in ("repPQparseRecipeParts","repPQparseRecipePartsRange","repSCParquetRangeTo"):
        sym=f"^zeros3[.]{name}$"
        out=subprocess.check_output([go,"tool","objdump","-s",sym,f],text=True)
        if not out: continue
        m=re.search(r"SUBQ \$0x([0-9a-f]+), SP",out)
        assert m, name
        print(v,name,int(m[1],16),sep="\t")
PY2
cd "$o/native"
"$o/raw/native.test" -test.run '^(TestDF45ProducerIdentity|TestMA522NativeProjection|TestRepParquetParallelReplayIsExact|TestMA486RecipeIdentity|TestB10SSTKindRanges|TestMA519UnitReaderParity|TestMA504MultiblockExtent)$' -test.v -test.count=1 >"$o/raw/exact.log" 2>&1
for k in base native alias alias native base;do
 v="$k"; test "$k" != alias || v=base
 cd "$o/$v"
 GOMAXPROCS=1 "$o/raw/$v.test" -test.run '^TestMA522PhysicalProjection$' -test.v -test.count=1 >>"$o/raw/$k.bench.log" 2>&1
done
for k in base native alias alias native base base alias native native alias base;do
 v="$k"; test "$k" != alias || v=base
 cd "$o/$v"
 GOMAXPROCS=1 "$o/raw/$v.test" -test.run '^TestMA525NarrowTracking$' -test.v -test.count=1 >>"$o/raw/$k.narrow.log" 2>&1
done
python3 "$q/code/summarize.py" "$o/raw" MA522 >"$o/raw/forward-summary.tsv"
python3 "$w/code/summarize_narrow.py" "$o/raw" >"$o/raw/narrow-summary.tsv"
python3 - "$o/raw" >"$o/raw/admission.log" <<'PY2'
import csv
from pathlib import Path
import sys
p=Path(sys.argv[1])
rows=list(csv.DictReader((p/"narrow-summary.tsv").open(),delimiter="\t"))
bad=[x for x in rows if x["metric"]=="cpu" and float(x["cpuRelativeToAliasMedian"])>1.08 and int(x["candidateAliasExceeds1.08"])>=3]
if bad:
    print("Hold: narrow CPU concern reproduced",bad)
    sys.exit(77)
wide=list(csv.DictReader((p/"forward-summary.tsv").open(),delimiter="\t"))
large=sum(1 for x in wide if x["n"]=="4096" and x["metric"]=="alloc_B_op" and float(x["base"])-float(x["native"])>=100*1024)
if large<2:
    print("Hold: expected allocation scope did not survive actual stack")
    sys.exit(78)
print("Physical and narrow timing admission passed for targeted QA",large)
PY2
cd "$o/native"
"$go" test -race -v -run '^(TestMA522NativeProjection|TestRepParquetParallelReplayIsExact|TestMA519UnitReaderParity|TestMA504MultiblockExtent|TestB10SSTKindRanges)$' -count=1 >"$o/raw/race.log" 2>&1
"$go" vet . >"$o/raw/vet.log" 2>&1
"$go" build -o "$o/raw/ma529-alone" zeros3.go >"$o/raw/build.log" 2>&1
(cd "$o/raw";sha256sum ma529-alone)> "$o/raw/standalone.sha256"
