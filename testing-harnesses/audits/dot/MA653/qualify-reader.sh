#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")";o="$PWD";d="$(dirname "$(dirname "$PWD")")"
export GOCACHE="$d/cache" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local PATH="$d/toolchain/go/bin:$PATH"
(cd ../df55;git apply --check "$o/reader-only-df55.patch")
cd selection
go test -c -o ../reader-pregen.test >../reader-pregen.log 2>&1
ZEROS3_PRODUCER_UPDATE=1 ../reader-pregen.test -test.v -test.run '^TestDF45ProducerIdentity$' -test.count=1 >../reader-update.log 2>&1
sha256sum zeros3.go >../reader-selected.sha256
go test -c -o ../reader-final.test >../reader-compile.log 2>&1
env -u ZEROS3_PRODUCER_UPDATE ../reader-final.test -test.v -test.run '^(TestDF45ProducerIdentity|TestMA653WholePackReaderContracts|TestDF22RemoteOffloadReadRecallCollect|TestDF55DeepVerifySeedsDiskCache|TestDF55ScanWindowRecallExactAndFewGets|TestDirectPack_BuilderEmitsSpecPackBytes)$' -test.count=1 >../reader-qualify.log 2>&1
go test -race -v -run '^(TestMA653WholePackReaderContracts|TestDF55DeepVerifySeedsDiskCache)$' -count=1 >../reader-race.log 2>&1
go vet zeros3.go >../reader-vet.log 2>&1
go build -trimpath -o ../reader-engine zeros3.go >../reader-build.log 2>&1
sha256sum ../reader-engine >../reader-binary.sha256
