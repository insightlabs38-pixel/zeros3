#!/bin/bash
set -euo pipefail
repo=${1:?repo}
parent=${2:?parent}
dest=${3:?destination}
grep -Eq '^[0-9a-f]{64} +\.\./tmp/ma45-engine$' raw/qualified.log
mkdir -p "$dest/MA45"/{code,raw,patches}
for m in stock hint; do python3 code/receipt.py "raw/hint-control/$m" >"raw/hint-control-$m.csv"; done
grep -E '^(PASS|ok|--- PASS:|MA45SIGNED|[a-f0-9]{64} +)|MA45(HASH|HELDOUT|CURSOR|REPLAY|LRU|WINDOW)' raw/qualified.log >raw/qualified-extract.log
cp README.md SCOPE.md NOTES.md NEXT.md REPRODUCE.md "$dest/MA45/"
cp code/{variants.py,adapt-hint-test.py,trace-window.py,profile_test.go,near_test.go,heldout_window_test.go,receipt.py,collect.py,ledgers.py,close-stage.sh,run-hint.sh,run-hint-control.sh,run-profile.sh,qualify-final.sh} "$dest/MA45/code/"
cp patches/*.patch "$dest/MA45/patches/"
cp raw/{scope.sha256,environment.txt,qualified-extract.log,qualification-initial-build.log,heldout.sha256,program-trace.log,active-end.txt,retarget.txt,patch-verify.log,hint-final-exact.log,hint-control-*.csv,hint-hint.csv,hint-stock.csv} "$dest/MA45/raw/"
python3 code/collect.py raw >"$dest/MA45/raw/process-measurements.csv"
python3 code/ledgers.py "$dest" "$repo" "$parent"
cat >"$dest/STATE.md" <<STATE
# ZeroS3 Dot research state

- MA45 closed EFFECTIVE, $(date -u +%FT%TZ). DF39 zeros3.go 81497–82284: four scoped retained patches. The whole digest is unchanged, range hash allocations went down by one, and native cache traces confirmed repeated second-entry directory/program cache hits. No broad end-to-end latency claim.
- Exact replay/extent observer, signed ZW2 and ZW3, authentic Lua ranges, residual-heavy control, grouped/loose lifecycle, targeted race, standalone, and patch round-trip in MA45. Last LR31 1a761fe59fcb682c3d3e0301dc5f5a0fddfd2f70. Latest checked active DF40 06bc045ba44eb3d6a88824419384fa438499ae12.
- Next MA46: contiguous authority reachability and adjacent planner inputs. Priority is the observed binary digest -> hex -> digest transition on scans without an observer; independently price graph ancestry and per-record summary memory. See MA45/NEXT.md. No lease yet claimed for MA46.
STATE
