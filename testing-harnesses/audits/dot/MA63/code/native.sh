#!/usr/bin/env bash
set -euo pipefail
d=$1
p="$PWD"
export PATH="$d/toolchain/go/bin:$PATH" GOCACHE="$d/cache" GOMAXPROCS=2 TMPDIR="$p/tmp"
mkdir -p tmp/variants/cache-core
python3 code/compose.py tmp/variants/reserve/zeros3.go tmp/variants/writer/zeros3.go tmp/variants/cache-core/zeros3.go
gofmt -w tmp/variants/cache-core/zeros3.go
diff -u --label a/zeros3.go base/zeros3.go --label b/zeros3.go tmp/variants/cache-core/zeros3.go >patches/cache-core.patch || test $? = 1
for mode in stock cache-core memo-both;do
 m=tmp/native-$mode;mkdir -p "$m"
 src="tmp/variants/$mode/zeros3.go"
 if [[ "$mode" = stock ]];then src=base/zeros3.go;fi
 cp "$src" "$m/"
 cp "$d/ma61/stock/go.mod" "$m/"
 for z in "$d"/ma61/stock/zeros3*_test.go;do test -e "$m/${z##*/}"||ln "$z" "$m/";done
 cp code/native_test.go "$m/ma63_native_test.go"
 (cd "$m";taskset -c 3,4 go test -c -o "../native-$mode.test") >"raw/build-native-$mode.txt" 2>&1
done
pat='^Test(DF24IncrementalLifecycle|C2NoChangeMemoInvalidates|MA63NativeCacheReceipt)$'
for mode in stock cache-core memo-both;do
 "tmp/native-$mode.test" -test.v -test.timeout 6m -test.run "$pat" >"raw/native-lifecycle-$mode.txt"
done
# A real bounded native cache lane supplements the direct 8/12 KiB controls.
for mode in stock cache-core;do
 ZEROS3_PLAN_CACHE=2 "tmp/native-$mode.test" -test.v -test.timeout 6m -test.run '^TestMA63NativeCacheReceipt$' >"raw/native-cap-$mode.txt"
done
for n in 16 640;do
 MA63_MEMO_FIXTURE="$p/tmp/memo-fixture-$n" MA63_MEMO_OBJECTS="$n" tmp/native-stock.test -test.v -test.timeout 5m -test.run '^TestMA63PrepareMemo$' >"raw/memo-fixture-$n.txt"
done
for mode in stock memo-exe memo-both;do
 src="tmp/variants/$mode/zeros3.go"
 if [[ "$mode" = stock ]];then src=base/zeros3.go;fi
 taskset -c 3,4 go build -trimpath -o "tmp/zeros3-$mode" "$src" >"raw/build-cli-$mode.txt" 2>&1
done
python3 code/cli.py >raw/cli.tsv
