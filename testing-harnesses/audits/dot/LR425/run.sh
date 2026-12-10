#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/.."
d=$(dirname "$PWD")
base="${BASE_SOURCE:-recovery-df67/src/zeros3.go}"
files=("$@")
if [ "${#files[@]}" = 0 ]; then
 files=(recovery-df67/df6768.tar.gz recovery-df67/df6566.tar.gz recovery-df67/sst-repro/data/wide_plain.sst)
fi
test "$(git hash-object "$base")" = 69fe59f69f83f946e624d04e9aa0627115785280
sha256sum "$base" "${files[@]}" >lr425/raw/input-pins.txt
{
 echo 'package main; import ("crypto/sha256";"encoding/binary";"fmt")'
 echo 'const ('
 sed -n '/^\s*cdcMinChunkSize\s*=/,/^\s*cdcMaskL\s*=/p' "$base"
 echo ')'
 sed -n '/^var gearTable = buildGearTable()/,/^const cdcMaskLookback = 16$/p' "$base"
} >lr425/src/cdc.go
cp lr425/seek.go lr425/src/seek.go
export GOMAXPROCS=1 GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local GOCACHE="$d/cache"
"$d/toolchain/go/bin/go" build -o lr425/src/lr425 lr425/src/{cdc,seek}.go
exec 9>native-stage-0329.lock;flock -w 1200 9
lr425/src/lr425 "${files[@]}" > lr425/raw/result.tsv
