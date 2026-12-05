#!/bin/bash
set -euo pipefail
repo=${1:?repository}
shift
[ "$#" -ge 1 ] || exit 3
pin=a87a40f288f58495b4ec8049522ff31cd2fb4d43
mkdir -p full raw patches patch-check selected/reference
printf '%s\n' "$@" >raw/reference-modes.txt
python3 code/variants.py base/zeros3.go selected fit single contiguous units reserve proof proof-main proof-probe sort
python3 code/variants.py base/zeros3.go selected/reference compose "$@"
for m in fit single contiguous units reserve proof proof-main proof-probe sort reference; do
 gofmt -w "selected/$m/zeros3.go"
 diff -u --label a/zeros3.go --label b/zeros3.go base/zeros3.go "selected/$m/zeros3.go" >"patches/$m.patch" || [ "$?" = 1 ]
 cp base/zeros3.go patch-check/
 (cd patch-check; git apply --check "../patches/$m.patch";git apply "../patches/$m.patch";cmp zeros3.go "../selected/$m/zeros3.go";sha256sum zeros3.go)
 sha256sum "patches/$m.patch"
done >raw/patch-verify.log
git -C "$repo" archive "$pin" | tar -xf - -C full
cp selected/reference/zeros3.go full/
cp code/{native_proof,sketch_piece,sort,published_base}_test.go full/
sortshim=stock
for m in "$@"; do if [[ "$m" = sort ]]; then sortshim=direct; fi; done
cp "code/sort-$sortshim.txt" full/sort_adapter_test.go
gofmt -w full/sort_adapter_test.go
(
 cd full
 GOMAXPROCS=3 go test -c -o ../tmp/ma47-qualified.test
 ../tmp/ma47-qualified.test -test.count=1 -test.timeout 8m -test.v -test.run '^(TestMA47(ExactSketch|ExactPieceEnds|ProofNative|WriteNativePieces|OrderExact|PublishedBaseProof)|TestAuthority(DeltaLifecycleAndReclaim|PlannerReusesPlansAndReverts|BaseRetentionAfterNamespacePruning)|TestB9(MixedLegacyAndGrouped|GroupedLifecycle)|TestDF30WindowedLifecycle)$'
 GOMAXPROCS=3 go test -race -count=1 -timeout 8m -run '^(TestMA47(ExactSketch|ExactPieceEnds|ProofNative|OrderExact|PublishedBaseProof)|TestB9ConcurrentGrouped)$' .
 GOMAXPROCS=3 go build -trimpath -o ../tmp/ma47-engine zeros3.go
 sha256sum zeros3.go ../tmp/ma47-qualified.test ../tmp/ma47-engine
)>raw/qualify.log 2>&1
