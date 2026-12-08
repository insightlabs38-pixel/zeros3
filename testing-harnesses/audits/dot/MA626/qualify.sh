#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/..";r="$PWD";d=$(dirname "$r");o="$r/ma626"
exec 9>"$d/.small-native-compiler.lock";flock 9
export GOCACHE="$d/cache" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local PATH="$d/toolchain/go/bin:$PATH"
cd "$o/native";sha256sum -c "$o/native.source.sha256"
match='^(TestMA626IndexedResolverMatchesOriginal|TestDF45ProducerIdentity|TestDF51EncoderGolden|TestTierPolicy_.*|TestTierRebalance_.*|TestLocality_RebalanceSplitKeepsSourceOrderPerTier)$'
"$o/native.test" -test.v -test.run "$match" -test.count=1 >"$o/qualification.log" 2>&1
go test -race -v -run '^(TestMA626IndexedResolverMatchesOriginal|TestTierPolicy_(RuleResolution|HottestReferenceWins)|TestTierRebalance_(DryRunThenApplyOnLooseChunks|MultipartRootsStaySafe)|TestDF49GraphConcurrentWrites)$' -count=1 >"$o/race.log" 2>&1
go vet . >"$o/vet.log" 2>&1
go build -o "$o/standalone" zeros3.go >"$o/build.log" 2>&1
(cd "$o";sha256sum standalone)> "$o/standalone.sha256"
