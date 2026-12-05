#!/bin/bash
set -euo pipefail
repo=${1:?repo}
parent=${2:?parent}
dest=${3:?destination}
grep -Eq '^[a-f0-9]{64} +\.\./tmp/ma46-engine$' raw/qualify.log
mkdir -p "$dest/MA46"/{code,raw,patches}
grep -E '^(PASS|ok|--- PASS:|[a-f0-9]{64} +)|MA46(REACH|NATIVE|VERIFY)' raw/qualify.log >raw/qualified-extract.log
cp README.md SCOPE.md METHOD.md NEXT.md REPRODUCE.md PLAN.md IDEAS-APPEND.md "$dest/MA46/"
cp code/{variants.py,reach_test.go,qualify.sh,verify_buf_test.go,empty_reach_test.go,native_reach_test.go,run-native.sh,run-verify.sh,run-extended.sh,run-screen.sh,adapt-sorted-test.py,adapt-state-test.py,binary_adapter.txt,stock_adapter.txt,ledgers.py,close-stage.sh,collect.py,receipt.py} "$dest/MA46/code/"
cp patches/*.patch "$dest/MA46/patches/"
cp raw/{scope.sha256,qualified-extract.log,retarget.txt,patch-verification.log,ext-*-exact.log,native-*-exact.log,*-verify-exact.log,native-*.csv,verify-*.csv,active-end.txt,environment.txt} "$dest/MA46/raw/"
python3 code/collect.py raw >"$dest/MA46/raw/process-measurements.csv"
python3 code/ledgers.py "$dest" "$repo" "$parent"
tip=$(cut -d' ' -f1 raw/active-end.txt)
cat >"$dest/STATE.md" <<STATE
# ZeroS3 Dot research state

- MA46 closed EFFECTIVE, $(date -u +%FT%TZ). DF39 rows 82285–82954 and Stage 3 dependency: binary authority refs, exact observer slice, smaller scan state and deeper output buffer reuse. On grouped native 64-pin scan without observer 1,563,772 to 1,474,473 B/scan and 2,726 to 1,711 allocations; 32-pin proof 20.38 to 12.25 MB/op with all full hashes still checked.
- Exact synthetic refs, native grouped/loose receipts and guard suites, focused race, standalone and reproducibility in MA46. Last MA45 aedc84c20da45e014ac8eadf8da995df09a60c64 and LR31 1a761fe59fcb682c3d3e0301dc5f5a0fddfd2f70; latest checked development tip $tip.
- Next LR32, recent primary-sourced bounded exact liveness/working-set research, distinct from the persisted locator and LR17 bundle sort. See MA46/NEXT.md. No lease yet claimed for LR32.
STATE
