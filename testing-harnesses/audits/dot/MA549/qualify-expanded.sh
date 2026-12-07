#!/usr/bin/env bash
set -euo pipefail
d=${1:?scratch root}; o="$d/ma549"
exec 9>"$d/.small-native-compiler.lock"; flock 9
test -s "$o/raw/summary.tsv" && test -s "$o/raw/producer-summary.tsv"
(cd "$o/raw";sha256sum -c binaries.sha256)
export GOCACHE="$d/cache-resume" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local MA492_DATA="$d/ma492/data" MA495_DATA="$d/ma495/data" MA522_DATA="$d/ma522/data" MA504_INPUT="$d/ma504/data" MA538_INPUTS="$d/ma541/input" MA534_INPUTS="$d/ma541/input" MA541_RACE_SCOPE=small
go="$d/toolchain/go/bin/go"
mapfile -t cpus < <(python3 -c 'import os; a=sorted(os.sched_getaffinity(0)); assert len(a)>1; print(a[0]); print(a[-1])')
for i in 0 1; do
 raw="$o/raw/pin-expanded-$i"; mkdir -p "$raw"
 if test -s "$raw/summary.tsv" && python3 "$o/code/summarize_producer.py" "$raw" 2 4 >"$raw/producer-summary.tsv"; then continue; fi
 order=(base native alias alias native base)
 if test "$i" = 1; then order=(alias native base base native alias);fi
 for k in "${order[@]}";do
    v="$k";test "$v" != alias || v=base
    cd "$o/$v"
    GOMAXPROCS=1 taskset -c "${cpus[i]}" bash -c 'grep "^Cpus_allowed_list:" /proc/self/status; exec "$@"' _ "$o/raw/$v.test" \
      -test.run '^TestMA522PhysicalProjection$/^(gisette-1024-none-v2|gisette-256-none-v2|gisette-dict-256-snappy-v1|har-128-zstd|har-561-uncompressed)[.]parquet$' -test.v -test.count=1 >>"$raw/$k.bench.log" 2>&1
 done
 python3 "$d/ma522/code/summarize.py" "$raw" MA522 >"$raw/summary.tsv"
 for k in "${order[@]}";do
   v="$k";test "$v" != alias || v=base
   cd "$o/$v"
   for f in "$MA492_DATA/har-128-zstd.parquet" "$MA492_DATA/har-16-uncompressed.parquet"; do
     MA503_FIXTURE="$f" GOMAXPROCS=1 taskset -c "${cpus[i]}" "$o/raw/$v.test" -test.run '^$' -test.bench '^BenchmarkMA503ParquetProducer$' -test.benchtime=4x -test.v -test.count=1 >>"$raw/$k.producer.log" 2>&1
   done
 done
 python3 "$o/code/summarize_producer.py" "$raw" 2 4 >"$raw/producer-summary.tsv"
done
cd "$o/native"; sha256sum -c "$o/raw/source.sha256"
"$go" test -race -v -run '^(TestMA537Layouts|TestMA524PlainValueCapacity|TestMA534FrontcodedPoints|TestMA538RealNamespacePoints|TestRepParquetParallelReplayIsExact|TestMA504MultiblockExtent|TestMA519UnitReaderParity|TestB10SSTKindRanges)$' -count=1 >"$o/raw/race.log" 2>&1
"$go" vet . >"$o/raw/vet.log" 2>&1
"$go" build -o "$o/raw/ma549-alone" zeros3.go >"$o/raw/build.log" 2>&1
(cd "$o/raw";sha256sum ma549-alone)> "$o/raw/standalone.sha256"
