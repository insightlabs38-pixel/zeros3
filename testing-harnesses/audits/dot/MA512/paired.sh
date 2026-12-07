#!/usr/bin/env bash
set -euo pipefail
root=${1:?scratch MA512}
export MA495_DATA=${2:?exact MA495 dataset}
export GOMAXPROCS=1 GOGC=72 GOMEMLIMIT=1800MiB
filter='^TestMA495IndependentWideParquet$/^(gisette-(64|1024)-none-v2\.parquet|gisette-(256|1024)-snappy-v2\.parquet)$'
for v in base ordinal alias alias ordinal base;do
 actual=$v;[ "$v" != alias ]||actual=base
 (cd "$root/$actual"; "$root/raw/$actual.test" -test.v -test.run "$filter") >>"$root/raw/$v.log" 2>&1
done
