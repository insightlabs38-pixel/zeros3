#!/bin/bash
set -euo pipefail
# Run only after full/ was safely built for the combined proof.
test -d full
cp native-table/defer/zeros3.go full/
export LR32_MISS_ONLY=1
(
 cd full
 GOMAXPROCS=3 go test -count=1 -timeout 6m -v -run '^(TestLR32(NativeTableGrowth|NativeTableThresholdPut|NativeRetained)|TestP3_ReachabilityMatchesReference_Healthy|TestReachability_CoversAllThreeRootCategories|TestAuthorityGCFailsClosedOnMissingBase|TestB9MixedLegacyAndGrouped)$' .
 GOMAXPROCS=3 go test -race -count=1 -timeout 6m -run '^(TestLR32(NativeTableGrowth|NativeTableThresholdPut)|TestB9ConcurrentGrouped)$' .
 GOMAXPROCS=3 go build -trimpath -o ../tmp/lr32-defer-engine zeros3.go
 sha256sum zeros3.go ../tmp/lr32-defer-engine
)>raw/defer-qualify.log 2>&1
