#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/..";r="$PWD";d=$(dirname "$r");o="$r/ma635"
exec 9>"$d/.small-native-compiler.lock";flock 9
export GOCACHE="$d/cache" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local PATH="$d/toolchain/go/bin:$PATH"
cd "$o/candidate"
cp "$o/snapshot_linux_test.go" ma635_snapshot_linux_test.go
MA635_LAZY=1 go test -v -count=1 -run '^(TestMA635.*|TestPackRun_.*|TestPackCompression_MixedObjectReadsAndRanges|TestDF45ProducerIdentity|TestDF23RemoteSpan.*|TestAuthorityConcurrentRangedReadsSharedCaches)$' . >"$o/qualify.log" 2>&1
MA635_LAZY=1 go test -race -v -count=1 -run '^(TestMA635.*|TestPackRun_ConcurrentReadersAndHTTP|TestPackRun_RangesMatchOrdinaryReads|TestPackCompression_MixedObjectReadsAndRanges|TestDF23RemoteSpanRaw)$' . >"$o/race.log" 2>&1
go vet . >"$o/vet.log" 2>&1
go build -o "$o/zeros3" zeros3.go >"$o/build.log" 2>&1
sha256sum "$o/zeros3" >"$o/build.sha256"
