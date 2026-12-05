#!/usr/bin/env bash
set -euo pipefail
d=$1;cd "$d/ma61"
export PATH="$d/toolchain/go/bin:$PATH" GOCACHE="$d/cache" GOMAXPROCS=3 TMPDIR="$d/ma61/tmp"
python3 code/summarize.py assembly >raw/assembly-pairs.tsv
choice=$(python3 - <<'PY'
import csv
rows=list(csv.DictReader(open("raw/assembly-pairs.tsv"),delimiter="\t"))
large=[r for r in rows if r["variant"]=="asm" and r["case"] in ("512-alt13","2048-alt13")]
assert len(large)==2
print("yes" if all(float(r["variant_B"])<.92*float(r["stock_B"]) and float(r["paired_ratio"])<1.10 for r in large) else "no")
PY
)
bash code/qualify.sh "$d" "$choice"
for m in perf-stock perf-selected;do
  mkdir -p "$m"; cp stock/go.mod "$m"/; for z in stock/zeros3*_test.go;do [ -e "$m/$(basename "$z")" ] || ln "$z" "$m/";done
  if [ "$m" = perf-stock ];then cp base/zeros3.go "$m"/;else cp selected/zeros3.go "$m"/;fi
  cp code/native_timing_test.go "$m/ma61_native_timing_test.go"
  (cd "$m";go test -c -o "../tmp/$m.test") >"raw/build-$m.txt" 2>&1
done
bash code/native-timing.sh "$d"
python3 code/native_summary.py >raw/native-perf-pairs.tsv
