#!/usr/bin/env bash
set -euo pipefail
r=$(realpath "$(dirname "$0")/..");cd "$r";out=studies/5606/out
root=/tmp/zs-rdf5606;mkdir -p "$root" large-temp/rdf5606 "$out"
test ! -f "$out/reference.exit" || exit "$(cat "$out/reference.exit")"
sha256sum -c "$out/inputs.sha256"
if ! sha256sum -c "$out/fixture.sha256";then
 mkdir -p /tmp/zs-rdf5603
 curl -fLsS --retry 2 --max-time 120 https://en-word.net/static/english-wordnet-2026.ttl.gz -o /tmp/zs-rdf5603/english-wordnet-2026.ttl.gz
fi
sha256sum -c "$out/fixture.sha256"
export PATH=/tmp/zs-go1275/go/bin:$PATH
test "$(go version)" = "go version go1.27.5 linux/amd64"
if ! PYTHONPATH=/tmp/zs-rdf5602/lib python -c 'import pyoxigraph;assert pyoxigraph.__version__=="0.5.14"';then python -m pip install --target /tmp/zs-rdf5602/lib --no-deps pyoxigraph==0.5.14;fi
export GOCACHE=/tmp/zs-alt5538cache GOMAXPROCS=1 GOTOOLCHAIN=local
set +e
go build -o "$root/reference" studies/5606/reference.go > "$out/build.txt" 2>&1
rc=$?;echo "$rc" > "$out/build.exit";if test "$rc" != 0;then exit "$rc";fi
if test "$(df -B1 --output=avail .|tail -1|tr -d ' ')" -lt 900000000 || test "$(df -B1 --output=avail /tmp|tail -1|tr -d ' ')" -lt 1100000000;then echo 'insufficient scoped workspace free before full producer' > "$out/resource-blocked.txt";exit 2;fi
if ! test -f "$out/producer.exit" || test "$(cat "$out/producer.exit")" != 0 || ! test -f large-temp/rdf5606/terms.bin;then
 PYTHONPATH=/tmp/zs-rdf5602/lib python studies/5606/spool.py /tmp/zs-rdf5603/english-wordnet-2026.ttl.gz large-temp/rdf5606/terms.bin > "$out/producer.txt" 2>&1
 rc=$?;echo "$rc" > "$out/producer.exit";if test "$rc" != 0;then exit "$rc";fi
fi
if ! test -f "$out/baseline.exit" || test "$(cat "$out/baseline.exit")" != 0;then
 nice -n10 /usr/bin/time -v -o "$out/baseline-time.txt" "$root/reference" large-temp/rdf5606/terms.bin "$root" baseline > "$out/baseline.txt" 2>&1
 rc=$?;echo "$rc" > "$out/baseline.exit";if test "$rc" != 0;then exit "$rc";fi
fi
nice -n10 /usr/bin/time -v -o "$out/banded-time.txt" "$root/reference" large-temp/rdf5606/terms.bin "$root" banded 32 > "$out/banded.txt" 2>&1
rc=$?;echo "$rc" > "$out/banded.exit";if test "$rc" != 0;then exit "$rc";fi
python - <<'PY' > "$out/reference.txt"
import re
from pathlib import Path
a=Path('studies/5606/out/baseline.txt').read_text();b=Path('studies/5606/out/banded.txt').read_text()
def sig(x):return re.search(r'terms(\d+) unique(\d+) dictSHA([a-f0-9]+) orderedIDSHA([a-f0-9]+)',x).groups()
assert sig(a)==sig(b);print('exact full corpus term and occurrence ID identity',*sig(a))
PY
rc=$?;echo "$rc" > "$out/reference.exit"
if test "$rc" = 0;then rm -- large-temp/rdf5606/terms.bin;fi
exit "$rc"
