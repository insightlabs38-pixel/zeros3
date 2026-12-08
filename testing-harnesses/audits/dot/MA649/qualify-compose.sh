#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")";o="$PWD";d="$(dirname "$(dirname "$PWD")")"
export GOCACHE="$d/cache" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local PATH="$d/toolchain/go/bin:$PATH" MA649_LIVE_SEED="$o/live/seed"
(cd ../ma650/selection;git apply --check "$o/ma649-from-ma650.patch")
cd selection
go test -c -o ../compose-pregen.test >../compose-pregen.log 2>&1
ZEROS3_PRODUCER_UPDATE=1 ../compose-pregen.test -test.v -test.run '^TestDF45ProducerIdentity$' -test.count=1 >../compose-update.log 2>&1
sha256sum zeros3.go >../compose-selected.sha256
go test -c -o ../compose-final.test >../compose-compile.log 2>&1
env -u ZEROS3_PRODUCER_UPDATE ../compose-final.test -test.v -test.run '^(TestDF45ProducerIdentity|TestMA649LiveOffloadOwnership|TestMA650VerifyFillsReopenedCacheAtPressure|TestDF22RemoteOffloadReadRecallCollect|TestDF55DeepVerifySeedsDiskCache)$' -test.count=1 >../compose-qualify.log 2>&1
go test -race -v -run '^(TestMA649LiveOffloadOwnership|TestMA650VerifyFillsReopenedCacheAtPressure)$' -count=1 >../compose-race.log 2>&1
go vet zeros3.go >../compose-vet.log 2>&1
go build -trimpath -o ../compose-engine zeros3.go >../compose-build.log 2>&1
sha256sum ../compose-engine >../compose-binary.sha256
