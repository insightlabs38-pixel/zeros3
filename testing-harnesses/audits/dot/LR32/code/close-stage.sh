#!/bin/bash
set -euo pipefail
repo=${1:?repo}
parent=${2:?parent}
dest=${3:?destination}
grep -Eq '^[0-9a-f]{64} +\.\./tmp/lr32-engine$' raw/native-qualify.log
grep -Eq '^[0-9a-f]{64} +\.\./tmp/lr32-defer-engine$' raw/defer-qualify.log
mkdir -p "$dest/LR32"/{code,raw,patches}
python3 code/parse_raw.py raw >raw/process-measurements.csv
{
 for f in raw/native-qualify.log raw/defer-qualify.log; do
  echo "== ${f##*/}"
  grep -E '^(PASS|ok|--- PASS:|[a-f0-9]{64} +)|LR32(GROW|THRESHOLD|RETAIN)' "$f"
 done
} >raw/qualified-extract.log
cp README.md METHOD.md NEXT.md REPRODUCE.md "$dest/LR32/"
cp code/{spool_test.go,run-native-table.sh,native_table.py,native_growth_test.go,run-capped.sh,run-spool-control.sh,qualify-native.sh,qualify-defer.sh,receipt.py,spool_summary.py,parse_raw.py,ledgers.py,close-stage.sh} "$dest/LR32/code/"
cp patches/*.patch "$dest/LR32/patches/"
cp raw/{source.sha256,environment.txt,active-end.txt,retarget.txt,native-patch-verify.log,native-retained-stock.log,native-capped-exact.log,native-summary-*.csv,capped-*.csv,qualified-extract.log,process-measurements.csv} "$dest/LR32/raw/"
python3 code/ledgers.py "$dest" "$repo" "$parent"
tip=$(cut -d' ' -f1 raw/active-end.txt)
cat >"$dest/STATE.md" <<STATE
# ZeroS3 Dot research state

- LR32 closed EFFECTIVE, $(date -u +%FT%TZ): five complete primary PDFs; exact prefix and bounded scratch explored, not recommended as defaults. Native digestTable fix grows only after proving the key is new; 65,536-key duplicate-boundary allocation 4.19 →3.15 MB/op. Dense reserve retained costs and alternative caps separately preserved.
- Exact roots/lengths/repeat checks, guarded maintenance, race and standalone verified. Last MA46 3e3457c3f53b32853b0ed36c3b6bc2175a2dd8be; latest checked development tip $tip.
- Next MA47, ordered sketch, piece assembly and proof staging, starting at DF39 row 82955 only if still the latest relevant closed source. See LR32/NEXT.md. No lease yet claimed for MA47.
STATE
