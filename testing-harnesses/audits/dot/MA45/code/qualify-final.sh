#!/bin/bash
set -euo pipefail
repo=${1:?repo}
pin=a87a40f288f58495b4ec8049522ff31cd2fb4d43
mkdir -p patches full tmp patch-check
python3 code/variants.py base/zeros3.go final compose residual-hint near-mru cursor digest
gofmt -w final/zeros3.go
for spec in 'residual-hint hint/residual-hint' 'second-entry near/near-mru' 'frame-cursor extras/cursor' 'range-hash extras/digest' 'combined final'; do
 read -r name src <<< "$spec"
 diff -u --label a/zeros3.go --label b/zeros3.go base/zeros3.go "$src/zeros3.go" >"patches/$name.patch" || [ "$?" = 1 ]
 cp base/zeros3.go patch-check/
 (
  cd patch-check
  git apply --check "../patches/$name.patch"
  git apply "../patches/$name.patch"
  cmp zeros3.go "../$src/zeros3.go"
  sha256sum zeros3.go
 )
 sha256sum "patches/$name.patch"
done >raw/patch-verify.log
git -C "$repo" archive "$pin" | tar -xf - -C full
cp final/zeros3.go full/
cp code/{cursor,near,window,heldout_window}_test.go full/
python3 code/adapt-hint-test.py code/replay_test.go full/replay_test.go
gofmt -w full/replay_test.go
export MA45_WHOLE_HASH_ONLY=1
(
 cd full
 GOMAXPROCS=3 go test -c -o ../tmp/ma45-qualified.test
 ../tmp/ma45-qualified.test -test.count=1 -test.timeout 8m -test.v -test.run '^(TestMA45(ExecExact|CacheOrder|WindowCursor|NativeWindowSigned|HeldoutWindow)|TestAuth(RangeExecutor|WindowedProgramValidation)|TestDF25(ResidualRoundTrip|NativeLifecycle)|TestDF30(ZW3RoundTrip|ZW3Malformed|WindowedLifecycle)|TestAuthority(DeltaLifecycleAndReclaim|ObjectRepairPreservesRecordUntilExactReplacement)|TestB9(MixedLegacyAndGrouped|GroupedLifecycle))$'
 GOMAXPROCS=3 go test -race -count=1 -timeout 8m -run '^(TestMA45(ExecExact|CacheOrder|WindowCursor|HeldoutWindow)|TestB9ConcurrentGrouped)$' .
 GOMAXPROCS=3 go build -trimpath -o ../tmp/ma45-engine zeros3.go
 sha256sum zeros3.go ../tmp/ma45-qualified.test ../tmp/ma45-engine
)>raw/qualified.log 2>&1
