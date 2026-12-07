#!/usr/bin/env bash
set -euo pipefail
d=${1:?scratch root}
q="$d/ma522"
o="$d/ma526"
exec 9>"$d/.small-native-compiler.lock";flock 9
(cd "$q/raw"; sha256sum -c binaries.sha256)
export GOMAXPROCS=1 GOGC=72 GOMEMLIMIT=2400MiB MA492_DATA="$d/ma492/data" MA495_DATA="$d/ma495/data" MA522_DATA="$q/data"
regex='^TestMA522PhysicalProjection$/^(gisette-1024-none-v2|gisette-dict-256-snappy-v1|har-16-uncompressed|har-561-uncompressed)[.]parquet$'
for k in base native alias alias native base base alias native native alias base;do
 v="$k";test "$v" != alias || v=base
 cd "$q/$v"
 "$q/raw/$v.test" -test.run "$regex" -test.v -test.count=1 >>"$o/raw/$k.bench.log" 2>&1
done
