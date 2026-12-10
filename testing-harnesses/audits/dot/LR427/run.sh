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
sha256sum "$base" "${files[@]}" >lr427/raw/input-pins.txt
{
 echo 'package main; import ("crypto/sha256";"encoding/binary";"fmt")'
 echo 'const ('
 sed -n '/^\s*cdcMinChunkSize\s*=/,/^\s*cdcMaskL\s*=/p' "$base"
 echo ')'
 sed -n '/^var gearTable = buildGearTable()/,/^const cdcMaskLookback = 16$/p' "$base"
} >lr427/src/cdc.go
cp lr427/measure.go lr427/src/measure.go
export GOMAXPROCS=1 GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local GOCACHE="$d/cache"
"$d/toolchain/go/bin/go" build -o lr427/src/lr427 lr427/src/{cdc,measure}.go
exec 9>native-stage-0329.lock;flock -w 1200 9
lr427/src/lr427 "${files[@]}" >lr427/raw/result.tsv
