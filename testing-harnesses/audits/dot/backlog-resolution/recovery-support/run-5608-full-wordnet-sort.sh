#!/usr/bin/env bash
set -euo pipefail
r=$(realpath "$(dirname "$0")/..");cd "$r";out=studies/5608/out
root=/tmp/zs-rdf5608;mkdir -p "$root" "$out" large-temp/rdf5606
test ! -f "$out/reference.exit" || exit "$(cat "$out/reference.exit")"
sha256sum -c "$out/inputs.sha256"
export PATH=/tmp/zs-go1275/go/bin:$PATH
test "$(go version)" = "go version go1.27.5 linux/amd64"
export GOCACHE=/tmp/zs-alt5538cache GOMAXPROCS=1 GOTOOLCHAIN=local
spool=large-temp/rdf5606/terms.bin
if ! test -f "$spool";then
 if ! sha256sum -c studies/5606/out/fixture.sha256;then
  mkdir -p /tmp/zs-rdf5603
  curl -fLsS --retry 2 --max-time 120 https://en-word.net/static/english-wordnet-2026.ttl.gz -o /tmp/zs-rdf5603/english-wordnet-2026.ttl.gz
 fi
 sha256sum -c studies/5606/out/fixture.sha256
 if ! PYTHONPATH=/tmp/zs-rdf5602/lib python -c 'import pyoxigraph;assert pyoxigraph.__version__=="0.5.14"';then python -m pip install --target /tmp/zs-rdf5602/lib --no-deps pyoxigraph==0.5.14;fi
 PYTHONPATH=/tmp/zs-rdf5602/lib python studies/5606/spool.py /tmp/zs-rdf5603/english-wordnet-2026.ttl.gz "$spool" > "$out/recovered-producer.txt"
fi
test "$(stat -c%s "$spool")" = 577561793
printf '2ae22edb91db375c3c2dfb6ee8ef1d82d55a8d948926f66386c3a3d6340a6a31  %s\n' "$spool"|sha256sum -c - > "$out/spool-verify.txt"
if test "$(df -B1 --output=avail /tmp|tail -1|tr -d ' ')" -lt 1100000000;then echo 'insufficient run space' > "$out/resource-blocked.txt";exit 2;fi
go build -o "$root/reference" studies/5606/reference.go
set +e
if ! test -f "$out/baseline.exit" || test "$(cat "$out/baseline.exit")" != 0;then
 nice -n10 python studies/5608/timed.py "$out/baseline-time.json" "$root/reference" "$spool" "$root" baseline > "$out/baseline.txt" 2>&1
 rc=$?;echo "$rc" > "$out/baseline.exit";if test "$rc" != 0;then exit "$rc";fi
fi
nice -n10 python studies/5608/timed.py "$out/banded-time.json" "$root/reference" "$spool" "$root" banded 32 > "$out/banded.txt" 2>&1
rc=$?;echo "$rc" > "$out/banded.exit";if test "$rc" != 0;then exit "$rc";fi
python - <<'PY' > "$out/reference.txt"
import re
from pathlib import Path
a=Path('studies/5608/out/baseline.txt').read_text();b=Path('studies/5608/out/banded.txt').read_text()
def sig(x):return re.search(r'terms(\d+) unique(\d+) dictSHA([a-f0-9]+) orderedIDSHA([a-f0-9]+)',x).groups()
assert sig(a)==sig(b);print('exact full corpus term and occurrence ID identity',*sig(a))
PY
rc=$?;echo "$rc" > "$out/reference.exit"
if test "$rc" = 0;then rm -- "$spool";fi
exit "$rc"
