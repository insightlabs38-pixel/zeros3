#!/usr/bin/env bash
set -euo pipefail
d=${1:?scratch root}; o="$d/ma537"; q="$d/ma522"
exec 9>"$d/.small-native-compiler.lock"; flock 9
(cd "$o/raw";sha256sum -c binaries.sha256)
export MA492_DATA="$d/ma492/data" MA495_DATA="$d/ma495/data" MA522_DATA="$q/data"
for k in base native alias alias native base;do
 v="$k"; test "$k" != alias || v=base
 cd "$o/$v"
 GOMAXPROCS=1 "$o/raw/$v.test" -test.run '^TestMA522PhysicalProjection$' -test.v -test.count=1 >>"$o/raw/$k.bench.log" 2>&1
done
python3 "$q/code/summarize.py" "$o/raw" MA522 >"$o/raw/summary.tsv"
