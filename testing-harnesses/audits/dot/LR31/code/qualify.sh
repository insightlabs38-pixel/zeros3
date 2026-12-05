#!/bin/bash
set -euo pipefail
repo=${1:?repo}
pin=a87a40f288f58495b4ec8049522ff31cd2fb4d43
base=$(pwd)
mkdir -p full tmp raw
git -C "$repo" archive "$pin" | tar -xf - -C full
cp code/{prefetch_test,native_test}.go full/
: "${MA44_ROOT:?the checked-out MA44 report directory}"
cp "$MA44_ROOT/code/"{body_test,signed_body_test}.go full/
for mode in stock sample8fast relative; do
 cp "native/$mode/zeros3.go" full/
 cp "native/$mode/helper_test.go" full/
 (
 cd full
 if [ "$mode" = stock ]; then
   go test -count=1 -v -timeout 2m -run '^TestLR31PrefetchWindows$' .
 else
   go test -count=1 -v -timeout 6m -run '^(TestLR31(NativeRead|NativeLocate|PrefetchWindows)|TestMA44(SignedBodyRecords|Exact)|TestB9(MixedLegacyAndGrouped|GroupedLifecycle)|TestAuthority(DeltaLifecycleAndReclaim|ObjectRepairPreservesRecordUntilExactReplacement))$' .
   go test -race -count=1 -timeout 6m -run '^(TestLR31(NativeRead|NativeLocate|PrefetchWindows)|TestB9ConcurrentGrouped)$' .
   go build -trimpath -o "$base/tmp/$mode-engine" zeros3.go
 fi
 sha256sum zeros3.go
 ) >"raw/qualify-$mode.log" 2>&1
done
