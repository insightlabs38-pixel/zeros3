#!/usr/bin/env bash
# Entry point relative to the durable audit directory, using existing Go 1.27.0.
set -euo pipefail
if (( $# != 2 )); then printf '%s\n' 'usage: build-df55-qualified-overlay.sh AUDIT_DOT_DIR NEW_RUN_DIR' >&2; exit 2; fi
audit="$(cd "$1";pwd)"
mkdir -- "$2"
root="$(cd "$2";pwd)"
test "$(go env GOVERSION)" = go1.27.0
export GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local
bash "$audit/reproduce/fetch-df55-test-source.sh" "$root/df55"
cd "$root/df55"
git apply --check "$audit/MA650/ma650-df55-combined.patch"
git apply "$audit/MA650/ma650-df55-combined.patch"
gofmt -w zeros3.go
awk '{print $1"  zeros3.go"}' "$audit/MA650/pregen.sha256" | sha256sum -c -
cp "$audit/MA648/ma648_stat_linux_test.go" .
cp "$audit/MA650/coverage_linux_test.go" ma650_coverage_linux_test.go
cp "$audit/MA650/ma650_reopened_linux_test.go" .
cp "$audit/MA650/ma650_verify_linux_test.go" .
go test -c -o "$root/pregen.test"
ZEROS3_PRODUCER_UPDATE=1 "$root/pregen.test" -test.run '^TestDF45ProducerIdentity$' -test.v -test.count=1
awk '{print $1"  zeros3.go"}' "$audit/MA650/selected.sha256" | sha256sum -c -
go test -c -o "$root/selection.test"
env -u ZEROS3_PRODUCER_UPDATE "$root/selection.test" -test.v -test.run '^(TestDF45ProducerIdentity|TestMA648NativeStartupStatParity|TestMA650(FailedRemovalKeepsCharge|ReopenedEvictionClean|VerifyFillsReopenedCacheAtPressure)|TestDF22RemoteOffloadReadRecallCollect|TestDF55(DeepVerifySeedsDiskCache|ScanWindowRecallExactAndFewGets|ForwardReaderAnyOrder|ScanBudgetBounded|DeepVerifyFewGetsAndExact)|TestDF23(DiskCacheRestart|DiskCacheEviction|NativeRemoteSpans))$' -test.count=1
go test -race -v -run '^(TestMA648NativeStartupStatParity|TestMA650(FailedRemovalKeepsCharge|ReopenedEvictionClean|VerifyFillsReopenedCacheAtPressure)|TestDF55DeepVerifySeedsDiskCache|TestDF22RemoteOffloadReadRecallCollect)$' -count=1
go vet zeros3.go
go build -trimpath -o "$root/zeros3" zeros3.go
sha256sum "$root/zeros3"
