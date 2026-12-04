#!/usr/bin/env bash
set -euo pipefail
here=$(cd "$(dirname "$0")";pwd);cd "$here"
go=$1 repo=$2 cache=$3
flags=${4:-parse,proofwrite,headers,buf,sha}
includeMigration=${5:-yes}
base=0905867a182544959692acbef8fc6bce9179aab8
export PATH="$(dirname "$go"):$PATH"
export GOCACHE="$cache" GOMAXPROCS=4 MA27_FIXTURES="$here/fixtures" MA27_DENSE="$here/dense-fixtures"
mkdir -p native-final
git -C "$repo" archive "$base" -- ':(glob)*' ':!testing-harnesses' ':!docs' | tar -xf - -C native-final
python3 variants.py zeros3.go variants/final-base.go "$flags"
if [[ $includeMigration = yes ]];then
 python3 migration.py variants/final-base.go variants/final-go
else cp variants/final-base.go variants/final-go;fi
"${go}fmt" -w variants/final-go
diff -u --label a/zeros3.go --label b/zeros3.go zeros3.go variants/final-go >patches/selected.stack.patch || test "$?" = 1
cp ma27_test.go ma27_review_test.go ma27_migration_test.go native-final/
(
 cd native-final
 git apply --check ../patches/selected.stack.patch;git apply ../patches/selected.stack.patch
 cmp zeros3.go ../variants/final-go
 "$go" test -c -o ../final.test . >../raw/final-build.log 2>&1
 "$go" build -o ../final-standalone zeros3.go
)
ZEROS3_TEST_BIN="$here/final-standalone" ./final.test -test.v -test.run='^Test(MA27(Wire|ChunkPlanner|Cursor|LegacyCopy|DenseWire)|Bundle_(RoundTripPreservesIdentityAndDeduplicates|ExportIsDeterministicAndAtomic|ExportIndependentOfPhysicalRepresentation|ImportNeverTouchesNamespaceOrFormat|CLI)|BundleDelta_(PlannerClassification|ExportImportRestoresTargetOverBase|SemanticsMetadataNewObjectsDeletesAndSameSnapshot|ExportDeterministicAndIndependentOfPhysicalRepresentation)|FB11DeltaChangesOnly|FB09MixedManifestsAndBundle|FBJ2GroupedReplay|P1C_MultipartCopyAndBundleRoundTripThroughSegments)$' >raw/final-focused.log 2>&1
cmp <(grep '^WIRE ' raw/stock.phase2-wire.log) <(grep '^WIRE ' raw/final-focused.log)
cmp <(grep '^DENSE ' raw/stock.review.log) <(grep '^DENSE ' raw/final-focused.log)
for n in 1 2 3 4 5; do
 if ((n%2)); then order='stock final'; else order='final stock'; fi
 for a in $order; do
  b="./stock.phase2";if [[ $a = final ]]; then b=./final.test;fi
  "$b" -test.run='^$' -test.bench='BenchmarkMA27Native/(tiny|catalog|large|distinct)/(atomic|full)$' -test.benchtime=8x -test.count=1 >"raw/holdout-$n-$a.log" 2>&1
 done
done
(
 cd native-final
 "$go" test -race -v -run '^Test(MA27(Wire|ChunkPlanner|Cursor|LegacyCopy)|Bundle_(RoundTripPreservesIdentityAndDeduplicates|ExportIsDeterministicAndAtomic)|BundleDelta_ExportImportRestoresTargetOverBase|FB11DeltaChangesOnly|FBJ2GroupedReplay)$' . >../raw/final-race.log 2>&1
 sha256sum zeros3.go ../final-standalone >../raw/final-hashes.txt
)
