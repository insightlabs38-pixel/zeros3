#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/..";r="$PWD";d=$(dirname "$r");o="$r/ma618"
exec 9>"$d/.small-native-compiler.lock";flock 9
export GOCACHE="$d/cache" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local PATH="$d/toolchain/go/bin:$PATH" MA616_GOLD="$r/ma616/gold"
cd "$o/native";sha256sum -c "$o/native.source.sha256"
match='^(TestMA618DryPlanNativeExact|TestDF45ProducerIdentity|TestTierPolicy_.*|TestTierRebalance_.*|TestDF23RebalanceRecodeOffload|TestLocality_RebalanceSplitKeepsSourceOrderPerTier|TestDirectPackLife_TierRebalanceBundlesAndLogicalHistoryUnchanged)$'
"$o/native.test" -test.v -test.run "$match" -test.count=1 >"$o/qualification.log" 2>&1
go test -race -v -run '^(TestMA618DryPlanNativeExact|TestTierRebalance_(DryRunThenApplyOnLooseChunks|MixedPacksAreRewritten|MultipartRootsStaySafe|SharedCheckpointBlocksStayHot)|TestDF49GraphConcurrentWrites)$' -count=1 >"$o/race.log" 2>&1
go vet . >"$o/vet.log" 2>&1
go build -o "$o/standalone" zeros3.go >"$o/build.log" 2>&1
(cd "$o";sha256sum standalone)> "$o/standalone.sha256"
