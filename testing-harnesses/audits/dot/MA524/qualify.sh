#!/usr/bin/env bash
set -euo pipefail
d=${1:?scratch root}; o="$d/ma524"; raw="$o/raw"
test -s "$raw/binaries.sha256"
exec 9>"$d/.small-native-compiler.lock"; flock 9
export GOCACHE="$d/cache-resume" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local MA492_DATA="$d/ma492/data"
go="$d/toolchain/go/bin/go"
mkdir -p "$raw/repeat"
n=0
for k in base native alias alias native base base alias native native alias base;do
 v="$k"; test "$k" != alias || v=base
 cd "$o/$v"
 part="$raw/repeat/$n-$k.log"
 if test ! -s "$part" || ! grep -q '^PASS$' "$part"; then
   GOMAXPROCS=1 "$raw/$v.test" -test.run '^TestMA524PhysicalFixed$/^(har-16-zstd[.]parquet|har-561-uncompressed[.]parquet|pa_none_plain[.]parquet)$' -test.v -test.count=1 >"$part" 2>&1
 fi
 n=$((n+1))
done
for k in base native alias; do printf '%s\n' "$raw"/repeat/*-"$k".log | sort -V | xargs cat >"$raw/repeat/$k.bench.log"; done
python3 "$o/code/summarize.py" "$raw/repeat" MA524 4 > "$raw/repeat/summary.tsv"
cd "$o/native"
"$go" test -race -run '^(TestMA524PlainValueCapacity|TestRepParquetParallelReplayIsExact)$' -count=1 -v >"$raw/race.log" 2>&1
"$go" vet . >"$raw/vet.log" 2>&1
"$go" build -o "$raw/ma524-alone" zeros3.go >"$raw/build.log" 2>&1
(cd "$raw";sha256sum ma524-alone)> "$raw/standalone.sha256"
