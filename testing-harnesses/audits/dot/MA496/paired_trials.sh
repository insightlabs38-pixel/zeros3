#!/usr/bin/env bash
set -euo pipefail
d=${1:?absolute audit scratch workspace}
run=${2:?exact input fixture dir}
out=${3:?output directory}
export MA495_DATA="$run" GOMAXPROCS=1 GOGC=72 GOMEMLIMIT=1800MiB
cases='^TestMA495IndependentWideParquet$/^(gisette-1024-none-v[12]\.parquet|gisette-256-snappy-v2\.parquet|gisette-64-none-v2\.parquet)$'
for round in 1 2 3 4;do
 if ((round%2)); then order=(base memo alias); else order=(alias memo base);fi
 for tag in "${order[@]}";do
  actual=$tag; [ "$tag" != alias ] || actual=base
  {
   printf 'MA496 round=%d label=%s\n' "$round" "$tag"
   (cd "$d/ma495/$actual"; "$out/$actual.test" -test.v -test.count=1 -test.run "$cases")
  } >> "$out/$tag.log"
 done
done
