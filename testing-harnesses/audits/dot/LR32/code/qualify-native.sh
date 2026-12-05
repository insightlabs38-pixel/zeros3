#!/bin/bash
set -euo pipefail
repo=${1:?repo}
mode=${2:-defer}
pin=a87a40f288f58495b4ec8049522ff31cd2fb4d43
mkdir -p full patch-check patches raw tmp
python3 code/native_table.py probe/stock.go.txt native-table
for m in defer reserve both; do
 gofmt -w "native-table/$m/zeros3.go"
 diff -u --label a/zeros3.go --label b/zeros3.go probe/stock.go.txt "native-table/$m/zeros3.go" >"patches/$m.patch" || [ "$?" = 1 ]
 cp probe/stock.go.txt patch-check/zeros3.go
 (
  cd patch-check
  git apply --check "../patches/$m.patch"
  git apply "../patches/$m.patch"
  cmp zeros3.go "../native-table/$m/zeros3.go"
  sha256sum zeros3.go
 )
 sha256sum "patches/$m.patch"
done >raw/native-patch-verify.log
git -C "$repo" archive "$pin" | tar -xf - -C full
cp "native-table/$mode/zeros3.go" full/
cp code/{live_index,native_growth}_test.go full/
export LR32_MISS_ONLY=1
(
 cd full
 GOMAXPROCS=3 go test -c -o ../tmp/lr32-qualified.test
 ../tmp/lr32-qualified.test -test.count=1 -test.timeout=7m -test.v -test.run '^(TestLR32(Exact|NativeTableGrowth|NativeTableThresholdPut|NativeRetained)|TestP3_ReachabilityMatchesReference_Healthy|TestReachability_CoversAllThreeRootCategories|TestAuthority(DeltaLifecycleAndReclaim|GCFailsClosedOnMissingBase)|TestB9(MixedLegacyAndGrouped|GroupedLifecycle))$'
 GOMAXPROCS=3 go test -race -count=1 -timeout=7m -run '^(TestLR32(NativeTableGrowth|NativeTableThresholdPut|NativeRetained)|TestB9ConcurrentGrouped|TestP3_ReachabilityMatchesReference_Healthy)$' .
 GOMAXPROCS=3 go build -trimpath -o ../tmp/lr32-engine zeros3.go
 sha256sum zeros3.go ../tmp/lr32-qualified.test ../tmp/lr32-engine
)>raw/native-qualify.log 2>&1
