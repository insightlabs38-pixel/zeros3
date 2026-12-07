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
o="$d/ma523"
test -s "$d/ma511/raw/binary.sha256"
test -s "$d/ma517/raw/input.sha256"
(cd "$d/ma517/data"; sha256sum -c "$d/ma517/raw/input.sha256")
mkdir -p "$o/native"
test -s "$o/native/zeros3.go" || cp -al "$d/ma511/extent/." "$o/native/"
cd "$o/native"
cp "$d/ma517/code/ma517_journal_validation_linux_test.go" .
cp zeros3.go independent.tmp; mv independent.tmp zeros3.go
git apply --no-index --check "$o/code/ma523-contiguous-frame-crc.patch"
git apply --no-index "$o/code/ma523-contiguous-frame-crc.patch"
sha256sum zeros3.go >"$o/raw/before-id.sha256"
export GOCACHE="$d/cache-resume" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local MA517_DATA="$d/ma517/data"
go="$d/toolchain/go/bin/go"
ZEROS3_PRODUCER_UPDATE=1 "$go" test -run '^TestDF45ProducerIdentity$' -count=1 >"$o/raw/identity-refresh.log" 2>&1
sha256sum zeros3.go >"$o/raw/source.sha256"
for k in base native partial;do
 case "$k" in base) v="$d/ma517/base";; native) v="$o/native";; partial) v="$d/ma517/native";; esac
 cd "$v"
 "$go" test -c -o "$o/raw/$k.test" >"$o/raw/$k.compile.log" 2>&1
done
cd "$o/native"
"$o/raw/native.test" -test.run '^(TestDF45ProducerIdentity|TestB10SSTKindRanges)$' -test.v -test.count=1 >"$o/raw/exact.log" 2>&1
for k in base native partial alias alias partial native base;do
 v="$k"; test "$k" != alias || v=base
 GOMAXPROCS=1 "$o/raw/$v.test" -test.run '^TestMA517JournalValidation$' -test.v -test.count=1 >>"$o/raw/$k.bench.log" 2>&1
done
