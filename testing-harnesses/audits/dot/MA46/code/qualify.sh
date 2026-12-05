#!/bin/bash
set -euo pipefail
repo=${1:?repository}
pin=a87a40f288f58495b4ec8049522ff31cd2fb4d43
mkdir -p full selected raw patches patch-check tmp
python3 code/variants.py base/zeros3.go selected exact binary small-state verify-buf reference lazy sorted binary-sorted ancestry
for m in exact binary small-state verify-buf reference lazy sorted binary-sorted ancestry; do
 gofmt -w "selected/$m/zeros3.go"
 diff -u --label a/zeros3.go --label b/zeros3.go base/zeros3.go "selected/$m/zeros3.go" >"patches/$m.patch" || [ "$?" = 1 ]
 cp base/zeros3.go patch-check/
 (cd patch-check; git apply --check "../patches/$m.patch"; git apply "../patches/$m.patch"; cmp zeros3.go "../selected/$m/zeros3.go"; sha256sum zeros3.go)
 sha256sum "patches/$m.patch"
done >raw/patch-verification.log
git -C "$repo" archive "$pin" | tar -xf - -C full
cp selected/reference/zeros3.go full/
cp code/{native_reach,verify_buf}_test.go full/
cp code/binary_adapter.txt full/adapter_test.go
rm -f full/ma46_sink_test.go
python3 code/adapt-state-test.py code/reach_test.go full/reach_test.go
gofmt -w full/{adapter,reach}_test.go
(
 cd full
 GOMAXPROCS=3 go test -c -o ../tmp/ma46-qualified.test
 ../tmp/ma46-qualified.test -test.count=1 -test.timeout 8m -test.v -test.run '^(TestMA46(ReachExact|ReachFallback|ReachLengths|NativeReachability|VerifyBufferNative)|TestP3_ReachabilityMatchesReference_Healthy|TestReachability_CoversAllThreeRootCategories|TestAuthority(DeltaLifecycleAndReclaim|GCFailsClosedOnMissingBase|ObjectRepairPreservesRecordUntilExactReplacement|RepFormAcrossStructuralKinds)|TestB9(MixedLegacyAndGrouped|GroupedLifecycle))$'
 GOMAXPROCS=3 go test -race -count=1 -timeout 6m -run '^(TestMA46(ReachExact|ReachFallback|ReachLengths|NativeReachability|VerifyBufferNative)|TestB9ConcurrentGrouped)$' .
 GOMAXPROCS=3 go build -trimpath -o ../tmp/ma46-engine zeros3.go
 sha256sum zeros3.go ../tmp/ma46-qualified.test ../tmp/ma46-engine
)>raw/qualify.log 2>&1
