#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/..";d=$(dirname "$PWD")
trap 'rc=$?; printf "%s\n" "$rc" >ma817/qualify.exit.tmp; mv -f ma817/qualify.exit.tmp ma817/qualify.exit' EXIT
export PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local GOCACHE="$d/cache" TMPDIR="$PWD/ma817/tmp"
gofmt -w ma817/source/{zeros3.go,ma817_test.go}
cp ma817/source/zeros3.go ma817/tmp/engine-before-stamp.go
(cd ma817/source;ZEROS3_PRODUCER_UPDATE=1 go test -race -short -v -run '^TestDF45ProducerIdentity$' -count=1 -timeout=95s)>ma817/raw/producer-regenerate.log 2>&1
sed '/^\/\/ BEGIN rgProducerSource$/,/^\/\/ END rgProducerSource$/d' ma817/source/zeros3.go >ma817/tmp/engine-after-nostamp.go
sed '/^\/\/ BEGIN rgProducerSource$/,/^\/\/ END rgProducerSource$/d' ma817/tmp/engine-before-stamp.go >ma817/tmp/engine-before-nostamp.go
cmp ma817/tmp/engine-before-nostamp.go ma817/tmp/engine-after-nostamp.go
diff -u --label a/zeros3.go --label b/zeros3.go df63/zeros3.go ma817/source/zeros3.go >ma817/fse-predefined-immutable.patch || test "$?" = 1
cp df63/zeros3.go ma817/reconstruct/
patch --batch --fuzz=0 -s -d ma817/reconstruct -p1 <ma817/fse-predefined-immutable.patch
cmp ma817/reconstruct/zeros3.go ma817/source/zeros3.go
(cd ma817/source;go test -race -short -v -run '^(TestMA817PredefinedFSEImmutableTables|TestMA817OrdinaryConcurrentZstdReplay|TestDF45ProducerIdentity)$' -count=1 -timeout=155s)>ma817/raw/qualify.log 2>&1
(cd ma817/source;CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -trimpath -o ../../ma817/zeros3.amd64 zeros3.go;CGO_ENABLED=0 GOOS=linux GOARCH=arm64 go build -trimpath -o ../../ma817/zeros3.arm64 zeros3.go)>ma817/raw/build.log 2>&1
sha256sum df63/zeros3.go ma817/source/zeros3.go ma817/zeros3.amd64 ma817/zeros3.arm64 >ma817/raw/SHA256SUMS
