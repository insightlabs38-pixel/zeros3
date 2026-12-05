#!/bin/bash
set -euo pipefail
repo=${1:?repo}
parent=${2:?parent}
dest=${3:?destination}
grep -Eq '^[a-f0-9]{64} +\.\./tmp/ma48-engine$' raw/qualify.log
diff <(grep -o 'MA48DELTAPLAN .*' raw/heldout-stock.log) <(grep -o 'MA48DELTAPLAN .*' raw/qualify.log)
diff <(grep -o 'MA48NATIVE .*' raw/native-stock-exact.log) <(grep -o 'MA48NATIVE .*' raw/qualify.log)
mkdir -p "$dest/MA48"/{code,raw,patches}
grep -E '^(PASS|ok|--- PASS:|[a-f0-9]{64} +)|MA48(ORDER|GROUP|NATIVE|DELTAPLAN)' raw/qualify.log >raw/qualified-extract.log
cp README.md SCOPE.md METHOD.md NEXT.md REPRODUCE.md "$dest/MA48/"
cp code/{planner_test.go,variants.py,stock_adapter.txt,union_adapter.txt,native_plan_test.go,threshold_test.go,run-native.sh,run-screen.sh,run-recheck.sh,qualify.sh,receipt.py,ledgers.py,collect.py,close-stage.sh} "$dest/MA48/code/"
cp patches/*.patch "$dest/MA48/patches/"
cp raw/{scope.sha256,environment.txt,fixtures.sha256,source.sha256,retarget.txt,active-end.txt,reference-modes.txt,patch-verify.log,qualified-extract.log,heldout-stock.log,native-*.csv,recheck-*.csv,native-*-exact.log} "$dest/MA48/raw/"
python3 code/collect.py raw >"$dest/MA48/raw/process-measurements.csv"
python3 code/ledgers.py "$dest" "$repo" "$parent"
tip=$(cut -d' ' -f1 raw/active-end.txt)
cat >"$dest/STATE.md" <<STATE
# ZeroS3 Dot research state

- MA48 closed EFFECTIVE, $(date -u +%FT%TZ). DF39 rows 83643–84277. Exact top-eight and score sizing: 65,536-history synthetic 9.09 to 2.36 MB/op. Native TAR group-guard/price reuse: 21.19 to 14.31 MB/op in the no-skip fixture, with exact plan decisions; clear-map accounting proven independently.
- Native TAR/delta plan receipts, actual indexed scope/reuse/lifecycle, race, standalone and independent patch reconstruction in MA48. Latest checked development tip $tip. Last MA47 992bfcc6728c430b0e0ad7a8cbe38c283505837d; LR32 28ee2311dbb61283db0c385144d2f8c92a8b7a12.
- Next LR33 exact early history/candidate scoring with primary literature, not repeating LR32 liveness or LR25 persisted lookup. See MA48/NEXT.md. No lease claimed for LR33 yet.
STATE
