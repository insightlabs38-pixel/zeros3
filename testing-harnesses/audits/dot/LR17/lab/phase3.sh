#!/usr/bin/env bash
set -euo pipefail
here=$(cd "$(dirname "$0")";pwd);cd "$here"
go=$1 cache=$2 repo=$3
export GOCACHE="$cache" GOMAXPROCS=4 LR17_NATIVE="$here/native-fixtures"
"$go" test -c -o lr17-stream.test . >raw/stream.build.log 2>&1
./lr17-stream.test -test.run='^TestLR17StreamingInput$' -test.v >raw/streaminput-exact.log
./lr17-stream.test -test.run='^$' -test.bench='BenchmarkLR17StreamInput' -test.benchtime=2x -test.count=3 >raw/streaminput.log
./lr17-stream.test -test.run='^$' -test.bench='BenchmarkLR17NativeBreakdown' -test.benchtime=8x -test.count=5 >raw/breakdown.log
for shape in unique repeat;do
 for arm in stock adaptive spill8k spill64k;do
  python3 rss.py "raw/rss-$shape-$arm.tsv" "raw/rss-bench-$shape-$arm.log" ./lr17-stream.test -test.run='^$' -test.bench="^BenchmarkLR17StreamInput$/^$shape$/^$arm$" -test.benchtime=2x -test.count=1
 done
done
pin=0905867a182544959692acbef8fc6bce9179aab8
mkdir native-final
git -C "$repo" archive "$pin" -- ':(glob)*' ':!testing-harnesses' ':!docs'|tar -xf - -C native-final
cp lr17*.go ma27_fixture_test.go native-final/
(
 cd native-final
 git apply --check ../patches/guarded-export.patch;git apply ../patches/guarded-export.patch
 cmp zeros3.go ../variant-go
 "$go" test -v -run '^Test(LR17(Native|AllEqual|StreamingInput)|Bundle_(RoundTripPreservesIdentityAndDeduplicates|ExportIsDeterministicAndAtomic)|BundleDelta_ExportImportRestoresTargetOverBase|FB11DeltaChangesOnly|FB09MixedManifestsAndBundle)$' . >../raw/final-focused.log 2>&1
 "$go" test -race -v -run '^Test(LR17(Native|AllEqual|StreamingInput)|Bundle_RoundTripPreservesIdentityAndDeduplicates|FB11DeltaChangesOnly)$' . >../raw/final-race.log 2>&1
 "$go" build -o ../final-standalone zeros3.go
 sha256sum zeros3.go ../final-standalone >../raw/final-hashes.txt
)
cmp <(grep '^LR17N ' raw/stock.native-exact.log) <(grep '^LR17N ' raw/final-focused.log)
