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
o="$d/ma517"
mkdir -p "$o/data"
test -s "$d/ma511/raw/binary.sha256"
for k in base native;do
 mkdir -p "$o/$k"
 test -s "$o/$k/zeros3.go" || cp -al "$d/ma511/extent/." "$o/$k/"
 cp "$o/code/ma517_journal_validation_linux_test.go" "$o/$k/"
done
export GOCACHE="$d/cache-resume" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local MA517_DATA="$o/data"
go="$d/toolchain/go/bin/go"
cd "$o/base"
if ! test -s "$o/raw/input.sha256";then
 "$go" test -run '^TestMA517BuildJournals$' -v -count=1 >"$o/raw/generate.log" 2>&1
 (cd "$o/data";sha256sum on.log off.log)> "$o/raw/input.sha256"
fi
(cd "$o/data";sha256sum -c "$o/raw/input.sha256")
cd "$o/native"
cp zeros3.go independent.tmp; mv independent.tmp zeros3.go
git apply --no-index --check "$o/code/ma517-validation-only-journal-view.patch"
git apply --no-index "$o/code/ma517-validation-only-journal-view.patch"
sha256sum zeros3.go >"$o/raw/before-id.sha256"
ZEROS3_PRODUCER_UPDATE=1 "$go" test -run '^TestDF45ProducerIdentity$' -count=1 >"$o/raw/identity-refresh.log" 2>&1
sha256sum zeros3.go >"$o/raw/source.sha256"
"$go" test -run '^(TestDF45ProducerIdentity|TestB10SSTKindRanges)$' -count=1 >"$o/raw/exact.log" 2>&1
for k in base native alias alias native base;do
 v="$k"; test "$k" != alias || v=base
 cd "$o/$v"
 GOMAXPROCS=1 "$go" test -run '^TestMA517JournalValidation$' -v -count=1 >>"$o/raw/$k.bench.log" 2>&1
done
