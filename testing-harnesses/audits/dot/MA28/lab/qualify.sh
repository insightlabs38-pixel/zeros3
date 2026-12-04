#!/usr/bin/env bash
set -euo pipefail
here=$(cd "$(dirname "$0")";pwd);cd "$here"
go=$1 cache=$2 repo=$3 flags=$4 im=$5 fields=$6
export PATH="$(dirname "$go"):$PATH"
export GOCACHE="$cache" GOMAXPROCS=4 MA28_WIRES="$here/native-wires"
mkdir -p native-final
pin=0905867a182544959692acbef8fc6bce9179aab8
git -C "$repo" archive "$pin" -- ':(glob)*' ':!testing-harnesses' ':!docs' | tar -xf - -C native-final
python3 variants.py zeros3.go variants/final-1.go "$flags"
python3 bound_manifest.py variants/final-1.go variants/final-2.go
if [[ $fields = yes ]];then python3 parsed.py variants/final-2.go variants/final-3.go;else cp variants/final-2.go variants/final-3.go;fi
if [[ $im = stream ]];then python3 importstream.py variants/final-3.go variants/final-go;else cp variants/final-3.go variants/final-go;fi
"${go}fmt" -w variants/final-go
diff -u --label a/zeros3.go --label b/zeros3.go zeros3.go variants/final-go >patches/selected.stack.patch || test "$?" = 1
cp ma28_test.go ma27_fixture_test.go native-final/
(
 cd native-final
 git apply --check ../patches/selected.stack.patch;git apply ../patches/selected.stack.patch
 cmp zeros3.go ../variants/final-go
 "$go" test -c -o ../final.test . >../raw/final-build.log 2>&1
 "$go" build -o ../final-standalone zeros3.go
)
ZEROS3_TEST_BIN="$here/final-standalone" ./final.test -test.v -test.run='^Test(MA28(ReadExact|ImportExact)|Bundle_(RoundTripPreservesIdentityAndDeduplicates|ExportIsDeterministicAndAtomic|ExportIndependentOfPhysicalRepresentation|ImportNeverTouchesNamespaceOrFormat|ImportIsIdempotentAndCollisionsFail|ImportUsesGroupedCASPublication|CLI)|BundleDelta_(PlannerClassification|ExportImportRestoresTargetOverBase|SemanticsMetadataNewObjectsDeletesAndSameSnapshot|ImportIsIdempotentAndNeverTouchesNamespaceOrFormat|ExportDeterministicAndIndependentOfPhysicalRepresentation)|FB11DeltaChangesOnly|FB09MixedManifestsAndBundle|P1C_MultipartCopyAndBundleRoundTripThroughSegments)$' >raw/final-focused.log 2>&1
cmp <(grep -E '^(READ|IMPORT) ' raw/stock-exact.log) <(grep -E '^(READ|IMPORT) ' raw/final-focused.log)
for n in 1 2 3 4 5;do
 if ((n%2));then order='stock final';else order='final stock';fi
 for a in $order;do
  "./$a.test" -test.run='^$' -test.bench='BenchmarkMA28Verify/(tiny|catalog|shared|wide)/(full|changes)' -test.benchtime=4x -test.count=1 >"raw/holdout-$n-$a.log"
  "./$a.test" -test.run='^$' -test.bench='BenchmarkMA28Reimport/(catalog|wide)' -test.benchtime=3x -test.count=1 >"raw/finalimport-$n-$a.log"
 done
done
(
 cd native-final
 "$go" test -race -v -run '^Test(MA28(ReadExact|ImportExact)|Bundle_(RoundTripPreservesIdentityAndDeduplicates|ImportIsIdempotentAndCollisionsFail)|BundleDelta_ExportImportRestoresTargetOverBase|FB11DeltaChangesOnly|FB09MixedManifestsAndBundle)$' . >../raw/final-race.log 2>&1
 sha256sum zeros3.go ../final-standalone >../raw/final-hashes.txt
)
