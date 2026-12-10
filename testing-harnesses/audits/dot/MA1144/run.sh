#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/.."
d=$(dirname "$PWD")
base="${BASE_SOURCE:-recovery-df67/src/zeros3.go}"
files=("$@")
if [ "${#files[@]}" = 0 ]; then
 files=(df6566/pristine/zeros3.go recovery-df67/src/zeros3.go recovery-df67/df6566.tar.gz recovery-df67/df6768.tar.gz recovery-df67/sst-repro/data/wide_plain.sst recovery-df67/sst-repro/data/wide_snappy.sst)
fi
test "$(git hash-object "$base")" = 69fe59f69f83f946e624d04e9aa0627115785280
sha256sum "$base" "${files[@]}" >ma1144/raw/input-pins.txt
{
 echo 'package main; import ("crypto/sha256";"encoding/binary";"fmt")'
 echo 'const ('
 sed -n '/^\s*cdcMinChunkSize\s*=/,/^\s*cdcMaskL\s*=/p' "$base"
 echo ')'
 sed -n '/^var gearTable = buildGearTable()/,/^const cdcMaskLookback = 16$/p' "$base"
} >ma1144/src/cdc.go
python3 ma1144/generate.py
cp ma1144/bench.go ma1144/src/bench.go
export GOMAXPROCS=1 GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local GOCACHE="$d/cache"
"$d/toolchain/go/bin/go" build -o ma1144/src/ma1144 ma1144/src/{cdc,parse,bench}.go
exec 9>native-stage-0329.lock;flock -w 1200 9
ma1144/src/ma1144 "${files[@]}" >ma1144/raw/result.tsv
