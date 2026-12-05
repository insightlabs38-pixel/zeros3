#!/bin/bash
set -euo pipefail
repo=${1:?repo}
parent=${2:?parent}
dest=${3:?destination}
grep -Eq '^[0-9a-f]{64} +\.\./tmp/ma47-engine$' raw/qualify.log
mkdir -p "$dest/MA47"/{code,raw,patches}
grep -E '^(PASS|ok|--- PASS:|[a-f0-9]{64} +)|MA47(SKETCH|PIECES|ORDER|PROOF|WRITE|PUBLISHED)' raw/qualify.log >raw/qualified-extract.log
cp README.md SCOPE.md METHOD.md NEXT.md REPRODUCE.md "$dest/MA47/"
cp code/{variants.py,sketch_piece_test.go,native_proof_test.go,published_base_test.go,sort_test.go,sort-stock.txt,sort-direct.txt,run-screen.sh,run-native.sh,run-sort.sh,run-secondary.sh,qualify.sh,ledgers.py,collect.py,close-stage.sh,receipt.py} "$dest/MA47/code/"
cp patches/*.patch "$dest/MA47/patches/"
cp raw/{scope.sha256,qualified-extract.log,environment.txt,retarget.txt,patch-verify.log,sort-*.csv,sort-*-exact.log,recheck-*.csv,threep-*.csv,native-*.csv,active-end.txt,reference-modes.txt} "$dest/MA47/raw/"
python3 code/collect.py raw >"$dest/MA47/raw/process-measurements.csv"
python3 code/ledgers.py "$dest" "$repo" "$parent"
tip=$(cut -d' ' -f1 raw/active-end.txt)
cat >"$dest/STATE.md" <<STATE
# ZeroS3 Dot research state

- MA47 closed EFFECTIVE, $(date -u +%FT%TZ). Qualified DF39 82955–83642: exact bottom-k work, streamed rolling sketch, native piece staging and small proof buffers; deterministic typed chronology. 4 KiB/sketch 1,008 to 248 B/op; 4 KiB/seven-probe proof 410,768 to 128,144 B/op. Verified exact bytes, real authority store layouts, race and standalone.
- Latest checked development tip $tip. Previous LR32 28ee2311dbb61283db0c385144d2f8c92a8b7a12. No references modified outside audit/dot.
- Next MA48, representation group plan construction, exact cost and candidate order, beginning at DF39 row 83643 only if still appropriate. See MA47/NEXT.md. No lease claimed for MA48 yet.
STATE
