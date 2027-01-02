#!/usr/bin/env bash
set -euo pipefail
r=$(realpath "$(dirname "$0")/..");cd "$r";out=studies/5673/out
export GOCACHE=/tmp/zs-dec31-gocache TMPDIR=/tmp/zs-native-stage-dec31 GOTOOLCHAIN=local GOPROXY=off GOMAXPROCS=2 GOGC=90 ZS_RDF5673=/tmp/zs-rdf5664/terms.json
mkdir -p "$GOCACHE" "$TMPDIR" "$out" /tmp/zs-rdf5664;exec 9>/tmp/native-stage-0329.lock;flock 9
test ! -f "$out/native-reference.exit" || exit "$(cat "$out/native-reference.exit")"
if [[ ! -f owner267/zeros3.go ]];then mkdir -p owner267;curl -fLsS --retry 2 --max-time 120 https://raw.githubusercontent.com/insightlabs38-pixel/zeros3/cd62e7e792a79ee058d6b00142d87c5ba508c3fa/zeros3.go -o owner267/zeros3.go;fi
test "$(git hash-object owner267/zeros3.go)" = 08ae5dfe8dfbe46c8d827c5d97676c5ae8282722
printf 'cfab7ef914e208323a4cd56882931d2ed6ab5d5b791541dadcc6187ce18adfed  owner267/zeros3.go\n'|sha256sum -c -
export PATH=/tmp/zs-go1275/go/bin:$PATH;test "$(go version)" = "go version go1.27.5 linux/amd64"
sha256sum -c "$out/inputs-preflight.sha256"
if ! sha256sum -c "$out/fixture.sha256";then
 mkdir -p /tmp/zs-rdf5602
 python - <<'PY'
from pathlib import Path
from concurrent.futures import ThreadPoolExecutor
import urllib.request,hashlib
p=Path('/tmp/zs-rdf5602');pin=Path('studies/5602/out/fixture-pin.txt').read_text().strip()
def get(line):
 h,n=line.split(None,1);f=p/n
 if f.exists() and hashlib.sha256(f.read_bytes()).hexdigest()==h:return
 b=urllib.request.urlopen('https://raw.githubusercontent.com/w3c/rdf-tests/'+pin+'/rdf/rdf12/'+n,timeout=30).read()
 assert hashlib.sha256(b).hexdigest()==h,n
 f.parent.mkdir(parents=True,exist_ok=True);f.write_bytes(b)
with ThreadPoolExecutor(max_workers=6) as e:list(e.map(get,Path('studies/5602/out/fixture.sha256').read_text().splitlines()))
PY
 if ! PYTHONPATH=/tmp/zs-rdf5602/lib python -c 'import pyoxigraph,rdf_converter';then python -m pip install --target /tmp/zs-rdf5602/lib pyoxigraph==0.5.14 rdf12conv==0.3.0;fi
 PYTHONPATH=/tmp/zs-rdf5602/lib python studies/5664/producer.py /tmp/zs-rdf5602 "$ZS_RDF5673" > "$out/producer.txt"
fi
sha256sum -c "$out/fixture.sha256"
if test "$(df -B1 --output=avail /tmp|tail -1|tr -d ' ')" -lt 1800000000;then go clean -cache;fi
build=$(mktemp -d "$TMPDIR/rdf-record5673.XXXXXX");trap 'rm -rf -- "$build"' EXIT
cp owner267/zeros3.go studies/5673/reference_test.go "$build/"
set +e;(cd "$build";go test -v -run '^TestNativeRDFRecordCarrier5673$' -timeout 20m zeros3.go reference_test.go) > "$out/native-stage.txt" 2>&1
rc=$?;set -e;echo "$rc" > "$out/native-reference.exit";exit "$rc"
