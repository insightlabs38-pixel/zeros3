#!/usr/bin/env bash
set -euo pipefail
r=$(realpath "$(dirname "$0")/..");cd "$r";out=studies/5655/out
test ! -f "$out/external-reference.exit" || exit "$(cat "$out/external-reference.exit")"
export PATH=/tmp/zs-go1275/go/bin:$PATH GOCACHE=/tmp/zs-alt5538cache GOMAXPROCS=1 GOTOOLCHAIN=local GOPROXY=off
test "$(go version)" = "go version go1.27.5 linux/amd64"
sha256sum -c "$out/inputs-preflight.sha256"
if ! sha256sum -c "$out/fixture.sha256";then
 mkdir -p /tmp/zs-rdf5603 /tmp/zs-rdf5655
 if ! test -f /tmp/zs-rdf5603/english-wordnet-2026.ttl.gz;then curl -fLsS --retry 2 --max-time 120 https://en-word.net/static/english-wordnet-2026.ttl.gz -o /tmp/zs-rdf5603/english-wordnet-2026.ttl.gz;fi
 PYTHONPATH=/tmp/zs-rdf5602/lib python -c 'import pyoxigraph;assert pyoxigraph.__version__=="0.5.14"' || exit 75
 PYTHONPATH=/tmp/zs-rdf5602/lib python studies/5603/spool.py /tmp/zs-rdf5603/english-wordnet-2026.ttl.gz /tmp/zs-rdf5603/terms.bin
 python studies/5655/role_spool.py /tmp/zs-rdf5603/terms.bin /tmp/zs-rdf5655/roles.bin
fi
sha256sum -c "$out/fixture.sha256"
mkdir -p large-temp;tmp=$(mktemp -d "$r/large-temp/rdf5655.XXXXXX");trap 'rm -rf -- "$tmp"' EXIT
go build -o "$tmp/stock" studies/5651/sorter.go
go build -o "$tmp/band" studies/5655/sorter_band.go
set +e
nice -n 10 python studies/5655/run.py "$tmp" /tmp/zs-rdf5655/roles.bin "$tmp/stock" "$tmp/band" > "$out/external-reference.txt" 2>&1
rc=$?;set -e;echo "$rc" > "$out/external-reference.exit";exit "$rc"
