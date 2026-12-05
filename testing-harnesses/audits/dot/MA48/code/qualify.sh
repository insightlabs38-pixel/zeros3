#!/bin/bash
set -euo pipefail
repo=${1:?repository}
shift
[ "$#" -ge 1 ] || exit 3
pin=a87a40f288f58495b4ec8049522ff31cd2fb4d43
mkdir -p full selected raw patches patch-check tmp
printf '%s\n' "$@" >raw/reference-modes.txt
python3 code/variants.py base/zeros3.go selected top hint rank clear union group guard reuse economics
python3 code/variants.py base/zeros3.go selected/reference compose "$@"
for m in top hint rank clear union group guard reuse economics reference; do
 gofmt -w "selected/$m/zeros3.go"
 diff -u --label a/zeros3.go --label b/zeros3.go base/zeros3.go "selected/$m/zeros3.go" >"patches/$m.patch" || [ "$?" = 1 ]
 cp base/zeros3.go patch-check/
 (cd patch-check; git apply --check "../patches/$m.patch";git apply "../patches/$m.patch";cmp zeros3.go "../selected/$m/zeros3.go";sha256sum zeros3.go)
 sha256sum "patches/$m.patch"
done >raw/patch-verify.log
git -C "$repo" archive "$pin" | tar -xf - -C full
cp code/{native_plan,planner,threshold}_test.go full/
cp code/stock_adapter.txt full/ma48_group_adapter_test.go
gofmt -w full/ma48_group_adapter_test.go
(
 cd full
 GOMAXPROCS=3 go test -count=1 -timeout 6m -v -run '^TestMA48(ThresholdOverBudget|NativeDeltaPlans)$' .
)>raw/heldout-stock.log 2>&1
cp selected/reference/zeros3.go full/
for m in "$@"; do
 if [[ "$m" == group || "$m" == union ]]; then
  cp code/union_adapter.txt full/ma48_group_adapter_test.go
  gofmt -w full/ma48_group_adapter_test.go
 fi
done
(
 cd full
 GOMAXPROCS=3 go test -c -o ../tmp/ma48-qualified.test
 ../tmp/ma48-qualified.test -test.count=1 -test.timeout 9m -test.v -test.run '^(TestMA48(OrderExact|GroupExact|NativePlannerCosts|NativeDeltaPlans|ThresholdOverBudget)|TestAuthority(PlannerRepGroupsExact|PlannerReusesPlansAndReverts|RepFormAcrossStructuralKinds|SimilarityIndexedCandidatesScopeAndFallback|SimilarityUsesScopedAliasForIndexedDiscovery|SimilarityOneTargetUsesPriorGeneration)|TestB9GroupedLifecycle)$'
 GOMAXPROCS=3 go test -race -count=1 -timeout 8m -run '^(TestMA48(OrderExact|GroupExact|NativePlannerCosts|NativeDeltaPlans)|TestAuthoritySimilarityIndexedCandidatesScopeAndFallback)$' .
 GOMAXPROCS=3 go build -trimpath -o ../tmp/ma48-engine zeros3.go
 sha256sum zeros3.go ../tmp/ma48-qualified.test ../tmp/ma48-engine
)>raw/qualify.log 2>&1
diff <(grep -o 'MA48DELTAPLAN .*' raw/heldout-stock.log) <(grep -o 'MA48DELTAPLAN .*' raw/qualify.log)
diff <(grep -o 'MA48NATIVE .*' raw/native-stock-exact.log) <(grep -o 'MA48NATIVE .*' raw/qualify.log)
