#!/usr/bin/env bash
# Reconstruct the tested integration from the immutable stock release in a fresh directory.
set -euo pipefail
if (( $# != 2 ));then echo 'usage: build-ma655-df55.sh AUDIT_DOT_DIR NEW_WORK_DIR' >&2;exit 2;fi
audit=$(cd "$1";pwd)
mkdir -- "$2";root=$(cd "$2";pwd)
test "$(go env GOVERSION)" = go1.27.0
export GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local
bash "$audit/reproduce/fetch-df55-test-source.sh" "$root/df55"
cd "$root/df55"
hash() { awk '{print $1"  zeros3.go"}' "$1" | sha256sum -c -; }
regenerate() {
  gofmt -w zeros3.go
  hash "$1"
  go test -c -o "$root/pregen.test"
  ZEROS3_PRODUCER_UPDATE=1 "$root/pregen.test" -test.run '^TestDF45ProducerIdentity$' -test.count=1
  hash "$2"
}
git apply --check "$audit/MA650/ma650-df55-combined.patch"
git apply "$audit/MA650/ma650-df55-combined.patch"
regenerate "$audit/MA650/pregen.sha256" "$audit/MA650/selected.sha256"
git apply --check "$audit/MA649/ma649-from-ma650.patch"
git apply "$audit/MA649/ma649-from-ma650.patch"
regenerate "$audit/MA649/pregen-composed.sha256" "$audit/MA649/compose-selected.sha256"
git apply --check "$audit/MA655/ma655-from-ma649.patch"
git apply "$audit/MA655/ma655-from-ma649.patch"
regenerate "$audit/MA655/pregen.sha256" "$audit/MA655/selected.sha256"
cp "$audit/MA648/ma648_stat_linux_test.go" "$audit/MA649/ma649_live_clean_linux_test.go" "$audit/MA650/ma650_reopened_linux_test.go" .
cp "$audit/MA650/ma650_verify_linux_test.go" "$audit/MA653/ma653_clean_linux_test.go" "$audit/MA654/ma654_clean_linux_test.go" .
go test -c -o "$root/selected.test"
export MA649_LIVE_SEED="$root/seed"
MA649_BUILD_LIVE_SEED=1 "$root/selected.test" -test.run '^TestMA649BuildLiveSeed$' -test.count=1
env -u ZEROS3_PRODUCER_UPDATE "$root/selected.test" -test.v -test.run '^(TestDF45ProducerIdentity|TestMA648NativeStartupStatParity|TestMA649LiveOffloadOwnership|TestMA650(ReopenedEvictionClean|VerifyFillsReopenedCacheAtPressure)|TestMA653WholePackReaderContracts|TestMA654CleanWorkerScratch|TestDF22RemoteOffloadReadRecallCollect|TestDF55DeepVerifySeedsDiskCache)$' -test.count=1
go test -race -v -run '^(TestMA649LiveOffloadOwnership|TestMA650VerifyFillsReopenedCacheAtPressure|TestMA654CleanWorkerScratch)$' -count=1
go vet zeros3.go
go build -trimpath -o "$root/zeros3" zeros3.go
sha256sum "$root/zeros3"
