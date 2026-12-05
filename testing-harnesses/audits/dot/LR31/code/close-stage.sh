#!/bin/bash
set -euo pipefail
repo=${1:?repo}
parent=${2:?parent}
dest=${3:?destination}
for m in stock sample8fast relative; do grep -Eq '^[a-f0-9]{64} +zeros3.go$' "raw/qualify-$m.log"; done
test -s raw/pressure-summary.csv
test -s raw/cursor-sample8fast.csv
{
 for m in stock sample8fast relative; do
  echo "== $m"
  grep 'LR31PREFETCH ' "raw/qualify-$m.log"
 done
 echo '== stock explicitly asking it to skip the zero-overlap window (measured baseline failed this stronger property)'
 cat raw/stock-zero-width-prefetch-observed.log
} >raw/prefetch-ablation.txt
{
 for m in stock sample8fast relative; do
  echo "== $m"
  grep -E '^(--- PASS:|PASS|ok[[:space:]]|[a-f0-9]{64} +zeros3.go$)|^MA44SIGNED' "raw/qualify-$m.log"
 done
} >raw/qualification.log
mkdir -p "$dest/LR31"/{code,raw,patches}
cp README.md METHOD.md REPRODUCE.md NEXT.md "$dest/LR31/"
cp code/{ledgers.py,collect.py,pressure_test.go,pressure-run.sh,cursor-control.sh,close-stage.sh,qualify.sh,verify-patches.sh,native-run.sh,prefetch_test.go,stock_adapter.go.txt,compact_adapter.go.txt} "$dest/LR31/code/"
cp patches/*.patch "$dest/LR31/patches/"
python3 code/collect.py raw >"$dest/LR31/raw/process-measurements.csv"
cp raw/{probe-oracle.tsv,native-receipts.txt,prefetch-ablation.txt,qualification.log,run-environment.txt,patch-verify.txt,retarget.txt,pressure-summary.csv,cursor-*.csv,nativebench-*.csv} "$dest/LR31/raw/"
python3 code/ledgers.py "$dest" "$repo" "$parent"
cat >"$dest/STATE.md" <<STATE
# ZeroS3 Dot research state

- LR31 closed PROMISING, $(date -u +%FT%TZ); four complete primary sources, 3,931,216 predecessor comparisons, native offset stride-8 tested on exact scratch range and CAS prefetch. At 8,192 pieces fresh cached 4 KiB fell from 65,885 to 8,541 B/op; no format change or general adoption claim.
- Exact patch series and all controls in LR31. Previous MA44 08b0cae9af393c46a359e219eab261344140a04d had closed DF39 through row 81496; latest checked DF40 active at a1737afe4600721df8e3e77974698ddbb7596de2.
- Next MA45, contiguous DF39 rows 81497–82284, scoped windowed authority replay, range execution, cache ordering, streaming digest lifetime. See LR31/NEXT.md. No lease claimed for MA45 yet.
STATE
