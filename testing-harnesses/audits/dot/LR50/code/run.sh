#!/usr/bin/env bash
# Run from LR50/ with a Go version accepted by the exact pinned repository.
set -euo pipefail
cd "$(dirname "$0")/.."
export GOMAXPROCS="${GOMAXPROCS:-2}"
mkdir -p base raw tmp/{stock,gotmp,early,archives}
export TMPDIR="$PWD/tmp/gotmp" LR50_FIXTURES="$PWD/tmp/early" LR50_ARCHIVES="$PWD/tmp/archives"
source_tree="${1:?argument: repository checkout with the recorded base commit}"
pin=71441eebdf2d614abc7c912fd19a150460d65c1b
git -C "$source_tree" show "$pin:zeros3.go" >base/zeros3.go
echo 'c33bf091e34ad50b64a982f9f0783415efa5b0ba2ca9945a6c3122077cda5432  base/zeros3.go' |sha256sum -c -
cp base/zeros3.go tmp/stock/
curl -fsSL https://codeload.github.com/golang/go/tar.gz/refs/tags/go1.25.0 -o "$LR50_ARCHIVES/go1.25.0.tar.gz"
curl -fsSL https://codeload.github.com/sqlite/sqlite/tar.gz/refs/tags/version-3.50.4 -o "$LR50_ARCHIVES/sqlite-3.50.4.tar.gz"
curl -fsSL https://codeload.github.com/libarchive/libarchive/tar.gz/refs/tags/v3.8.1 -o "$LR50_ARCHIVES/libarchive-3.8.1.tar.gz"
sha256sum -c raw/archives.sha256
python3 code/variants.py
for mode in stock hash xor selected bounded capped; do code/compile.sh "$mode"; done
LR50_BUILD_FIXTURES=yes tmp/stock/audit.test -test.v -test.run='^TestLR50MakeFixtures$'
for mode in stock hash xor selected bounded capped; do
 bounded=no;[ "$mode" != bounded ] || bounded=yes
 LR50_BOUNDED="$bounded" tmp/$mode/audit.test -test.v -test.run='^TestLR50(ExactWire|Recover|Install)$' >"raw/repro-matrix-$mode.txt"
 diff -u <(sed -n 's/.*wire \([0-9].*\)/\1/p' raw/repro-matrix-stock.txt) <(sed -n 's/.*wire \([0-9].*\)/\1/p' "raw/repro-matrix-$mode.txt")
done
if [ "${LR50_BENCH:-0}" = 1 ]; then
 export GOMAXPROCS=1
 mkdir -p raw/repro
 for rep in 1 2 3 4 5; do
  modes='stock selected hash xor bounded'; [ "$((rep%2))" != 0 ] || modes='bounded xor hash selected stock'
  for mode in $modes; do
   GOGC=100 tmp/$mode/audit.test -test.run='^$' -test.bench=BenchmarkLR50 -test.benchtime=160ms -test.benchmem > "raw/repro/bench-$rep-$mode.txt"
  done
 done
 python3 code/summarize.py raw/repro
fi
