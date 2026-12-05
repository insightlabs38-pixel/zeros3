#!/usr/bin/env bash
set -euo pipefail
mode=$1 repo=$2
pin=a87a40f288f58495b4ec8049522ff31cd2fb4d43
mkdir -p tmp raw base
export TMPDIR="$PWD/tmp" GOMAXPROCS=3
p="$PWD"
git -C "$repo" show "$pin:zeros3.go" >base/zeros3.go
sha256sum -c raw/source.sha256
src(){
 local m=$1
 local d="tmp/variants/$m"
 mkdir -p "$d"
 cp base/zeros3.go "$d/"
 if [[ "$m" != stock ]];then (cd "$d";git apply --check "$p/patches/$m.patch";git apply "$p/patches/$m.patch");fi
}
root_test(){
 local m=$1 d="tmp/native-$1"
 src "$m"
 mkdir -p "$d"
 git -C "$repo" archive "$pin" go.mod $(git -C "$repo" ls-tree --name-only "$pin"|grep '^zeros3.*_test.go$')|tar -xf - -C "$d"
 cp "tmp/variants/$m/zeros3.go" "$d/"
 cp code/native_test.go "$d/ma63_native_test.go"
 cp code/native_warm_test.go "$d/ma63_native_warm_test.go"
 (cd "$d";go test -c -o "../native-$m.test")
}
case "$mode" in
controls|benchmark)
 for m in stock reserve writer buffer encode-both scan scan-bulk scan-batch memo-exe memo-meta memo-both cache-core reader;do
  src "$m"
  cp code/{probe_test,read_bench_test}.go "tmp/variants/$m/"
  (cd "tmp/variants/$m";go test -c -o "../../$m.test" zeros3.go probe_test.go read_bench_test.go)
  fix=;if [[ "$m" = reserve || "$m" = cache-core ]];then fix=1;fi
  MA63_EXPECT_RESERVE_FIX="$fix" "tmp/$m.test" -test.v -test.run '^TestMA63' >"raw/replay-$m.txt"
 done
 if [[ "$mode" = benchmark ]];then
   bash code/bench.sh
   for i in 1 2 3 4;do
     if ((i%2));then z='stock scan scan-bulk scan-batch';r='stock reader';c=${CPU_1:-2};rc=6;
     else z='scan-batch scan-bulk scan stock';r='reader stock';c=${CPU_2:-5};rc=7;fi
     for m in $z;do GOMAXPROCS=1 taskset -c "$c" "tmp/$m.test" -test.cpu 1 -test.run '^$' -test.bench '^BenchmarkMA63Scan$' -test.benchmem -test.benchtime=110ms >"raw/bench-scan-deep-$m-$i.txt";done
     for m in $r;do GOMAXPROCS=1 taskset -c "$rc" "tmp/$m.test" -test.cpu 1 -test.run '^$' -test.bench '^BenchmarkMA63CacheRead$' -test.benchmem -test.benchtime=90ms >"raw/bench-reader-$m-$i.txt";done
   done
   for x in scan scan-deep cache memo reader;do python3 code/summarize.py "$x" >"raw/$x-pairs.tsv";done
 fi
 ;;
native)
 for m in stock cache-core memo-both reader scan-batch;do
   root_test "$m"
   "tmp/native-$m.test" -test.v -test.timeout 8m -test.run '^Test(DF24IncrementalLifecycle|C2NoChangeMemoInvalidates|MA63NativeCacheReceipt)$' >"raw/replay-native-$m.txt"
 done
 for m in stock cache-core;do
   for b in 1 2;do ZEROS3_PLAN_CACHE="$b" "tmp/native-$m.test" -test.v -test.run '^TestMA63NativeCacheReceipt$' >"raw/replay-cap-$b-$m.txt";done
 done
 if [[ -n "${MA63_FIXTURES:-}" ]];then
   bash code/native-timing.sh "$MA63_FIXTURES"
   python3 code/native-summary.py >raw/native-timing-pairs.tsv
   for i in 1 2 3;do
      if ((i%2));then z='stock reader';c=${CPU_1:-2};else z='reader stock';c=${CPU_2:-5};fi
      for f in df32 text-wide;do
        for m in $z;do
           MA63_FAMILY="$f" GOMAXPROCS=1 taskset -c "$c" "tmp/native-$m.test" -test.v -test.timeout 7m -test.run '^TestMA63NativeReadWarm$' >"raw/warm-$f-$m-$i.txt"
        done
      done
   done
   python3 code/warm-summary.py >raw/warm-pairs.tsv
 fi
 ;;
cli)
 root_test stock
 for n in 16 640;do
  MA63_MEMO_FIXTURE="$p/tmp/memo-fixture-$n" MA63_MEMO_OBJECTS="$n" tmp/native-stock.test -test.v -test.run '^TestMA63PrepareMemo$'
 done
 for m in stock memo-exe memo-both;do
  src "$m"
  go build -trimpath -o "tmp/zeros3-$m" "tmp/variants/$m/zeros3.go"
 done
 # Use a fresh scratch copy so no warmed CLI stores are present.
 python3 code/cli.py >raw/cli.tsv
 python3 code/cli-cold.py >raw/cli-cold.tsv
 python3 code/cli-summary.py >raw/cli-pairs.tsv
 ;;
qualification)
 for m in cache-core reader;do
   src "$m"
   cp code/probe_test.go "tmp/variants/$m/"
   (cd "tmp/variants/$m";fix=;if [[ "$m" = cache-core ]];then fix=1;fi;MA63_EXPECT_RESERVE_FIX="$fix" go test -race -v -run '^TestMA63' zeros3.go probe_test.go)
 done
 for m in cache-core memo-both reader scan-batch;do
   root_test "$m"
   (cd "tmp/native-$m";go vet .;go build -trimpath -o "../zeros3-$m" zeros3.go)
 done
 (cd tmp/native-cache-core;go test -race -v -timeout 8m -run '^Test(DF24IncrementalLifecycle|MA63NativeCacheReceipt)$' .)
 ;;
*) printf 'unknown mode %s\n' "$mode" >&2;exit 2;;
esac
