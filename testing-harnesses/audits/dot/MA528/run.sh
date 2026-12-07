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
o="$d/ma528"
mkdir -p "$o/data"
test -s "$d/ma523/raw/summary.tsv"
export GOCACHE="$d/cache-resume" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local MA528_DATA="$o/data"
go="$d/toolchain/go/bin/go"
for k in base native;do
 src="$d/ma517/base"; if [ "$k" = native ]; then src="$d/ma523/native"; fi
 mkdir -p "$o/$k"; test -s "$o/$k/zeros3.go" || cp -al "$src/." "$o/$k/"
 cp "$o/code/ma528_verify_real_store_linux_test.go" "$o/$k/"
 cd "$o/$k"
 if [ "$k" = base ];then sha256sum -c "$d/ma511/raw/source.sha256";else sha256sum -c "$d/ma523/raw/source.sha256";fi
 "$go" test -c -o "$o/raw/$k.test" >"$o/raw/$k.compile.log" 2>&1
done
cd "$o/base"
"$o/raw/base.test" -test.run '^TestMA528Generate$' -test.v -test.count=1 >"$o/raw/generate.log" 2>&1
# Capture the whole fixture inventory once, excluding transient store lock files.
(cd "$o/data"; find . -type f ! -iname '*lock*' -print0 | sort -z | xargs -0 sha256sum)> "$o/raw/data-inventory.tsv"
sha256sum "$o/raw/data-inventory.tsv" > "$o/raw/inventory.sha256"
for k in base native alias alias native base;do
 v="$k"; test "$k" != alias || v=base
 cd "$o/$v"
 GOMAXPROCS=1 "$o/raw/$v.test" -test.run '^TestMA528VerifyPhysical$' -test.v -test.count=1 >>"$o/raw/$k.bench.log" 2>&1
done
(cd "$o/data";sha256sum -c "$o/raw/data-inventory.tsv")> "$o/raw/inventory-after.log"
