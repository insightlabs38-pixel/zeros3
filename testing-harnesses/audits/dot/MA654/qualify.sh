#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")";o="$PWD";d="$(dirname "$(dirname "$PWD")")"
export GOCACHE="$d/cache" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local PATH="$d/toolchain/go/bin:$PATH"
(cd ../ma653/selection;git apply --check "$o/worker-proof-from-ma653.patch")
cd selection
go test -c -o ../worker-pregen.test >../worker-pregen.log 2>&1
ZEROS3_PRODUCER_UPDATE=1 ../worker-pregen.test -test.v -test.run '^TestDF45ProducerIdentity$' -test.count=1 >../worker-update.log 2>&1
sha256sum zeros3.go >../worker-selected.sha256
go test -c -o ../worker-final.test >../worker-compile.log 2>&1
env -u ZEROS3_PRODUCER_UPDATE ../worker-final.test -test.v -test.run '^(TestDF45ProducerIdentity|TestMA654CleanWorkerScratch|TestMA653WholePackReaderContracts|TestDF22RemoteOffloadReadRecallCollect|TestDF55DeepVerifySeedsDiskCache|TestDF55ScanWindowRecallExactAndFewGets)$' -test.count=1 >../worker-qualify.log 2>&1
go test -race -v -run '^(TestMA654CleanWorkerScratch|TestDF55DeepVerifySeedsDiskCache)$' -count=1 >../worker-race.log 2>&1
go vet zeros3.go >../worker-vet.log 2>&1
go build -trimpath -o ../worker-engine zeros3.go >../worker-build.log 2>&1
sha256sum ../worker-engine >../worker-binary.sha256
