#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")"
o="$PWD";d="$(dirname "$(dirname "$o")")"
export GOCACHE="$d/cache" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local PATH="$d/toolchain/go/bin:$PATH"
(cd ../df55; git apply --check "$o/ma650-df55-combined.patch")
cd selection
go test -c -o ../pregen.test >../pregen-compile.log 2>&1
ZEROS3_PRODUCER_UPDATE=1 ../pregen.test -test.v -test.run '^TestDF45ProducerIdentity$' -test.count=1 >../producer-update.log 2>&1
sha256sum zeros3.go >../selected.sha256
go test -c -o ../selected.test >../selected-compile.log 2>&1
env -u ZEROS3_PRODUCER_UPDATE ../selected.test -test.v -test.run '^(TestDF45ProducerIdentity|TestMA648NativeStartupStatParity|TestMA650(FailedRemovalKeepsCharge|ReopenedEvictionClean|VerifyFillsReopenedCacheAtPressure)|TestDF22RemoteOffloadReadRecallCollect|TestDF55(DeepVerifySeedsDiskCache|ScanWindowRecallExactAndFewGets|ForwardReaderAnyOrder|ScanBudgetBounded|DeepVerifyFewGetsAndExact)|TestDF23(DiskCacheRestart|DiskCacheEviction|NativeRemoteSpans))$' -test.count=1 >../qualify.log 2>&1
go test -race -v -run '^(TestMA648NativeStartupStatParity|TestMA650(FailedRemovalKeepsCharge|ReopenedEvictionClean|VerifyFillsReopenedCacheAtPressure)|TestDF55DeepVerifySeedsDiskCache|TestDF22RemoteOffloadReadRecallCollect)$' -count=1 >../race.log 2>&1
go vet zeros3.go >../vet.log 2>&1
go build -trimpath -o ../selected-engine zeros3.go >../build.log 2>&1
sha256sum ../selected-engine >../binary.sha256
