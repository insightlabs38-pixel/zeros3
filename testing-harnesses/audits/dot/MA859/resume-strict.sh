#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";d=$(dirname "$PWD")
exec 9>native-stage-0329.lock
flock -w 1200 9
if [ -f ma859/qualify.exit ] && [ "$(cat ma859/qualify.exit)" = 0 ];then exit 0;fi
trap 'rc=$?;printf "%s\n" "$rc" >ma859/qualify.exit.tmp;mv ma859/qualify.exit.tmp ma859/qualify.exit' EXIT
test "$(cat ma858/zstd-control.exit)" = 0
export PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local GOCACHE="$d/cache" TMPDIR="$PWD/ma859/tmp"
cp ma858/data/*.parquet ma859/data/
grep -q '^--- PASS: TestDF45ProducerIdentity' ma859/raw/producer-regenerate.log
cmp ma859/tmp/no-stamp-tmp.go ma859/tmp/no-stamp-source.go
cmp ma859/reconstruct/zeros3.go ma859/source/zeros3.go
(cd ma859/source;go test -race -short -v -run '^(TestMA859NativeCheckedParquetRanges|TestRepParquetParallelReplayIsExact|TestDF45ProducerIdentity)$' -count=1 -timeout=190s)>ma859/raw/qualify.log 2>&1
(cd ma859/source;CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -trimpath -o ../../ma859/zeros3.amd64 zeros3.go;CGO_ENABLED=0 GOOS=linux GOARCH=arm64 go build -trimpath -o ../../ma859/zeros3.arm64 zeros3.go)>ma859/raw/build.log 2>&1
sha256sum df63/zeros3.go ma859/source/zeros3.go ma859/zeros3.{amd64,arm64} >ma859/raw/SHA256SUMS
